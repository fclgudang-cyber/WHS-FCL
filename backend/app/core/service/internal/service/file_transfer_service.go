package service

import (
	"context"
	"io"
	"net/http"
	"path"
	"strings"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data"

	storageV1 "github.com/Mikdad-Force/Ghost/api/gen/go/storage/service/v1"

	"github.com/Mikdad-Force/Ghost/pkg/netutil"
	"github.com/Mikdad-Force/Ghost/pkg/oss"

	"github.com/tx7do/go-crud/viewer"
)

// FileTransferService is the core-side file transfer service implementation.
// Note: this service is not registered in grpc_server.go (still dead code),
// the actually active upload path is the admin/app-side FileTransferService (which correctly uses
// auth.FromContext). If enabled here later, follow the admin/app side and add fileId ownership checks for DownloadFile
// add fileId ownership checks and disable the raw StorageObject/DownloadUrl selectors.
type FileTransferService struct {
	storageV1.UnimplementedFileTransferServiceServer

	log *log.Helper

	mc       *oss.MinIOClient
	fileRepo *data.FileRepo
}

func NewFileTransferService(
	ctx *bootstrap.Context,
	mc *oss.MinIOClient,
	fileRepo *data.FileRepo,
) *FileTransferService {
	return &FileTransferService{
		log:      ctx.NewLoggerHelper("file-transfer/service/core-service"),
		mc:       mc,
		fileRepo: fileRepo,
	}
}

func parseKey(key string) (folder, filename, ext string) {
	if key == "" {
		return "", "", ""
	}

	// uniformly strip leading slashes but keep the middle path
	key = strings.TrimPrefix(key, "/")

	// if it ends with '/', treat it as a directory
	if strings.HasSuffix(key, "/") {
		f := strings.TrimSuffix(key, "/")
		return f, "", ""
	}

	// directory part
	dir := path.Dir(key)
	if dir == "." {
		dir = ""
	}

	base := path.Base(key)

	// handle dotfiles (e.g. .env): treat as no extension if and only if there is a single leading dot and no other dots
	if strings.HasPrefix(base, ".") && strings.Count(base, ".") == 1 {
		return dir, base, ""
	}

	// find the last dot as the extension separator (a leading dot does not count)
	idx := strings.LastIndex(base, ".")
	if idx <= 0 {
		// no extension, or the dot is at the start (leading-dot case already handled)
		return dir, base, ""
	}

	name := base[:idx]
	ext = strings.ToLower(base[idx+1:])

	return dir, name, ext
}

// recordFile record file metadata to the database
func (s *FileTransferService) recordFile(
	ctx context.Context,
	tenantID, userID uint32,
	sourceFileName string,
	info minio.UploadInfo,
	downloadUrl string,
) error {

	dir, fileName, ext := parseKey(info.Key)

	if _, err := s.fileRepo.Create(ctx, &storageV1.CreateFileRequest{
		Data: &storageV1.File{
			Provider:      trans.Ptr(storageV1.OSSProvider_MINIO),
			BucketName:    trans.Ptr(info.Bucket),
			SaveFileName:  trans.Ptr(fileName + "." + ext),
			FileDirectory: trans.Ptr(dir),
			FileName:      trans.Ptr(sourceFileName),
			Extension:     trans.Ptr(ext),
			FileGuid:      trans.Ptr(uuid.New().String()),
			Size:          trans.Ptr(uint64(info.Size)),
			LinkUrl:       trans.Ptr(downloadUrl),
			CreatedBy:     trans.Ptr(userID),
			TenantId:      trans.Ptr(tenantID),
		},
	}); err != nil {
		s.log.Errorf("Failed to create file record: %v", err)
		return err
	}
	return nil
}

// directUploadFile upload a file directly
func (s *FileTransferService) directUploadFile(ctx context.Context, req *storageV1.UploadFileRequest) (*storageV1.UploadFileResponse, error) {
	if req == nil || req.StorageObject == nil {
		return nil, storageV1.ErrorUploadFailed("unknown storageObject")
	}

	// Streaming upload: the reader is injected by the handler via context. This service is currently not registered,
	// here reader is always nil, keeping the signature consistent with the admin/app side for future enabling.
	reader, objectSize := oss.UploadReaderFromContext(ctx)
	if reader == nil || objectSize <= 0 {
		return nil, storageV1.ErrorUploadFailed("unknown fileData")
	}

	if req.GetMime() == "" {
		return nil, storageV1.ErrorUploadFailed("unknown mime type")
	}

	if req.GetSourceFileName() == "" {
		return nil, storageV1.ErrorUploadFailed("unknown source file name")
	}

	if req.StorageObject.BucketName == nil {
		req.StorageObject.BucketName = trans.Ptr(oss.ContentTypeToBucketName(req.GetMime()))
	}

	if req.StorageObject.ObjectName == nil {
		req.StorageObject.ObjectName = trans.Ptr(
			oss.EnsureObjectName(
				req.GetStorageObject().GetFileDirectory(),
				req.GetSourceFileName(),
				req.GetMime(),
				oss.GenerateFileNameTypeUUID,
			),
		)
	}

	info, _, downloadUrl, err := s.mc.UploadFile(
		ctx,
		req.GetStorageObject().GetBucketName(),
		req.GetStorageObject().GetObjectName(),
		req.GetMime(),
		reader, objectSize,
	)
	if err != nil {
		return nil, err
	}

	// take the operator identity from the viewer rather than trusting tenantId/userId in the request body.
	// consistent with the value pattern in file_repo.go Update/Delete.
	uid, hasUser := viewerUserIDFromContext(ctx)
	tid := uint32(0)
	hasTenant := false
	if vc, exist := viewer.FromContext(ctx); exist && vc != nil {
		tid = uint32(vc.TenantID())
		hasTenant = tid != 0
	}
	if !hasTenant || !hasUser {
		return nil, storageV1.ErrorUploadFailed("missing operator identity")
	}

	if err = s.recordFile(
		ctx,
		tid, uid,
		req.GetSourceFileName(),
		info, downloadUrl); err != nil {
		return nil, err
	}

	return &storageV1.UploadFileResponse{
		ObjectName: trans.Ptr(downloadUrl),
	}, nil
}

// presignedUploadFile upload a file via presigned URL
func (s *FileTransferService) presignedUploadFile(ctx context.Context, req *storageV1.UploadFileRequest) (*storageV1.UploadFileResponse, error) {
	// The presigned upload path is disabled: it cannot reliably record file metadata server-side
	// (sourceFileName/tenantId/userId/sha256 cannot be obtained from MinIO event notifications,
	// and x-amz-meta-* can be forged by clients). All current uploads go through directUploadFile
	// (server-side relay, correctly persisted). When presigned direct upload becomes a real requirement, a full loop of
	// a complete loop of MinIO event notifications + a pending-confirmation table + callback endpoint + periodic cleanup.
	_ = req
	return nil, storageV1.ErrorUploadFailed("presigned upload is not implemented, use direct upload instead")
}

// UploadFile upload a file
func (s *FileTransferService) UploadFile(ctx context.Context, req *storageV1.UploadFileRequest) (*storageV1.UploadFileResponse, error) {
	if req == nil {
		return nil, storageV1.ErrorUploadFailed("invalid request")
	}
	switch req.Source.(type) {
	case *storageV1.UploadFileRequest_File:
		return s.directUploadFile(ctx, req)

	case *storageV1.UploadFileRequest_Presign:
		return s.presignedUploadFile(ctx, req)

	default:
		return nil, storageV1.ErrorUploadFailed("unknown upload source")
	}
}

// downloadFileFromURL download file content from a given URL
func (s *FileTransferService) downloadFileFromURL(ctx context.Context, downloadUrl string) (*storageV1.DownloadFileResponse, error) {
	parsedURL, err := netutil.ValidateURL(downloadUrl)
	if err != nil {
		return nil, storageV1.ErrorDownloadFailed("%s", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "GET", parsedURL.String(), nil)
	if err != nil {
		return nil, storageV1.ErrorDownloadFailed("%s", err)
	}

	client := netutil.SafeHTTPClient()
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, storageV1.ErrorDownloadFailed("%s", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusPartialContent {
		return nil, storageV1.ErrorDownloadFailed("unexpected status: %s", resp.Status)
	}

	fileData, err := io.ReadAll(netutil.LimitReader(resp.Body))
	if err != nil {
		return nil, storageV1.ErrorDownloadFailed("%s", err)
	}

	return &storageV1.DownloadFileResponse{
		Content: &storageV1.DownloadFileResponse_File{
			File: fileData,
		},
	}, nil
}

// DownloadFile download a file
func (s *FileTransferService) DownloadFile(ctx context.Context, req *storageV1.DownloadFileRequest) (*storageV1.DownloadFileResponse, error) {
	if req == nil {
		return nil, storageV1.ErrorDownloadFailed("invalid request")
	}
	switch req.Selector.(type) {
	case *storageV1.DownloadFileRequest_FileId:
		resp, err := s.fileRepo.Get(ctx, &storageV1.GetFileRequest{
			QueryBy: &storageV1.GetFileRequest_Id{Id: req.GetFileId()},
		})
		if err != nil {
			return nil, storageV1.ErrorDownloadFailed("file not found")
		}

		req.Selector = &storageV1.DownloadFileRequest_StorageObject{
			StorageObject: &storageV1.StorageObject{
				BucketName: resp.BucketName,
				ObjectName: trans.Ptr(resp.GetFileDirectory() + resp.GetSaveFileName()),
			},
		}

		return s.mc.DownloadFile(ctx, req)

	case *storageV1.DownloadFileRequest_StorageObject:
		return s.mc.DownloadFile(ctx, req)

	case *storageV1.DownloadFileRequest_DownloadUrl:
		return s.downloadFileFromURL(ctx, req.GetDownloadUrl())

	default:
		return nil, storageV1.ErrorDownloadFailed("unknown download selector")
	}
}
