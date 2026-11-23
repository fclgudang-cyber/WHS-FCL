package service

import (
	"context"
	"io"
	"net/http"
	"path"
	"strings"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/minio/minio-go/v7"

	"github.com/tx7do/go-utils/id"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	appV1 "github.com/Mikdad-Force/Ghost/api/gen/go/app/service/v1"
	storageV1 "github.com/Mikdad-Force/Ghost/api/gen/go/storage/service/v1"

	"github.com/Mikdad-Force/Ghost/pkg/middleware/auth"
	"github.com/Mikdad-Force/Ghost/pkg/netutil"
	"github.com/Mikdad-Force/Ghost/pkg/oss"
)

type FileTransferService struct {
	appV1.FileTransferServiceHTTPServer

	log *log.Helper

	mc                *oss.MinIOClient
	fileServiceClient storageV1.FileServiceClient
}

func NewFileTransferService(
	ctx *bootstrap.Context,
	mc *oss.MinIOClient,
	fileServiceClient storageV1.FileServiceClient,
) *FileTransferService {
	return &FileTransferService{
		log:               ctx.NewLoggerHelper("file-transfer/service/app-service"),
		mc:                mc,
		fileServiceClient: fileServiceClient,
	}
}

func parseKey(key string) (folder, filename, ext string) {
	if key == "" {
		return "", "", ""
	}

	// Strip leading slashes consistently, but preserve intermediate paths
	key = strings.TrimPrefix(key, "/")

	// If it ends with '/', treat it as a directory
	if strings.HasSuffix(key, "/") {
		f := strings.TrimSuffix(key, "/")
		return f, "", ""
	}

	// Directory part
	dir := path.Dir(key)
	if dir == "." {
		dir = ""
	}

	base := path.Base(key)

	// Handle dotfiles (e.g. .env): treat as no extension if and only if there is exactly one leading dot and no other dots
	if strings.HasPrefix(base, ".") && strings.Count(base, ".") == 1 {
		return dir, base, ""
	}

	// Find the last dot as the extension separator (a leading dot does not count)
	idx := strings.LastIndex(base, ".")
	if idx <= 0 {
		// No extension, or the dot is at the start (leading-dot case already handled)
		return dir, base, ""
	}

	name := base[:idx]
	ext = strings.ToLower(base[idx+1:])

	return dir, name, ext
}

// recordFile records file metadata to the database
func (s *FileTransferService) recordFile(
	ctx context.Context,
	tenantID, userID uint32,
	sourceFileName string,
	info minio.UploadInfo,
	downloadUrl string,
) error {

	dir, fileName, ext := parseKey(info.Key)

	if _, err := s.fileServiceClient.Create(ctx, &storageV1.CreateFileRequest{
		Data: &storageV1.File{
			Provider:      trans.Ptr(storageV1.OSSProvider_MINIO),
			BucketName:    trans.Ptr(info.Bucket),
			SaveFileName:  trans.Ptr(fileName + "." + ext),
			FileDirectory: trans.Ptr(dir),
			FileName:      trans.Ptr(sourceFileName),
			Extension:     trans.Ptr(ext),
			FileGuid:      trans.Ptr(id.NewGUIDv7(false)),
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

// directUploadFile uploads a file directly
func (s *FileTransferService) directUploadFile(ctx context.Context, req *storageV1.UploadFileRequest) (*storageV1.UploadFileResponse, error) {
	if req == nil || req.StorageObject == nil {
		return nil, storageV1.ErrorUploadFailed("unknown storageObject")
	}

	// Streaming upload: the reader is injected into the context by the handler, no longer taken from the proto []byte field.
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

	// Get operator info
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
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

	if err = s.recordFile(
		ctx,
		operator.GetTenantId(), operator.GetUserId(),
		req.GetSourceFileName(),
		info, downloadUrl); err != nil {
		// If metadata write fails, roll back the uploaded object to avoid orphaned files
		if delErr := s.mc.DeleteFile(ctx, req.GetStorageObject().GetBucketName(), req.GetStorageObject().GetObjectName()); delErr != nil {
			s.log.Errorf("cleanup orphaned object after recordFile failure failed: %s", delErr.Error())
		}
		return nil, err
	}

	return &storageV1.UploadFileResponse{
		ObjectName: trans.Ptr(downloadUrl),
	}, nil
}

// presignedUploadFile uploads a file via presigned URL
//
// The presigned direct-upload path is disabled: kept in sync with the core service. This path
// cannot reliably record file metadata on the server side (sourceFileName/tenantId/userId/sha256
// cannot be obtained from MinIO event notifications, and x-amz-meta-* can be forged by clients),
// producing orphaned objects that are not stored in the database. All uploads currently go
// through directUploadFile (server-side relay, correctly persisted). If presigned direct upload
// becomes a hard requirement, a full closed loop with MinIO event notifications + a pending
// confirmation table + callback endpoint + periodic cleanup must be introduced.
func (s *FileTransferService) presignedUploadFile(ctx context.Context, req *storageV1.UploadFileRequest) (*storageV1.UploadFileResponse, error) {
	_ = req
	return nil, storageV1.ErrorUploadFailed("presigned upload is not implemented, use direct upload instead")
}

// uploadFile is the shared dispatch logic for uploads; both POST and PUT entry points converge here.
func (s *FileTransferService) uploadFile(ctx context.Context, req *storageV1.UploadFileRequest) (*storageV1.UploadFileResponse, error) {
	switch req.Source.(type) {
	case *storageV1.UploadFileRequest_File:
		return s.directUploadFile(ctx, req)

	case *storageV1.UploadFileRequest_Presign:
		return s.presignedUploadFile(ctx, req)

	default:
		return nil, storageV1.ErrorUploadFailed("unknown upload source")
	}
}

// PostUploadFile uploads a file via POST
func (s *FileTransferService) PostUploadFile(ctx context.Context, req *storageV1.UploadFileRequest) (*storageV1.UploadFileResponse, error) {
	return s.uploadFile(ctx, req)
}

// PutUploadFile uploads a file via PUT
func (s *FileTransferService) PutUploadFile(ctx context.Context, req *storageV1.UploadFileRequest) (*storageV1.UploadFileResponse, error) {
	return s.uploadFile(ctx, req)
}

// downloadFileFromURL downloads file content from the given URL
func (s *FileTransferService) downloadFileFromURL(ctx context.Context, downloadContext string) (*storageV1.DownloadFileResponse, error) {
	parsedURL, err := netutil.ValidateURL(downloadContext)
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

// DownloadFile downloads a file
func (s *FileTransferService) DownloadFile(ctx context.Context, req *storageV1.DownloadFileRequest) (*storageV1.DownloadFileResponse, error) {
	// Downloads must use fileId for ownership validation: the StorageObject/DownloadUrl selectors
	// cannot be associated with file metadata and are disabled for external callers to prevent
	// unauthorized downloads and SSRF.
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	switch req.Selector.(type) {
	case *storageV1.DownloadFileRequest_FileId:
		resp, err := s.fileServiceClient.Get(ctx, &storageV1.GetFileRequest{
			QueryBy: &storageV1.GetFileRequest_Id{Id: req.GetFileId()},
		})
		if err != nil {
			return nil, storageV1.ErrorDownloadFailed("file not found")
		}

		// Ownership check: the file's tenant must equal the caller's tenant, otherwise reject.
		if resp.GetTenantId() != operator.GetTenantId() {
			return nil, storageV1.ErrorDownloadFailed("forbidden: file does not belong to caller's tenant")
		}

		req.Selector = &storageV1.DownloadFileRequest_StorageObject{
			StorageObject: &storageV1.StorageObject{
				BucketName: resp.BucketName,
				ObjectName: trans.Ptr(resp.GetFileDirectory() + resp.GetSaveFileName()),
			},
		}

		return s.mc.DownloadFile(ctx, req)

	case *storageV1.DownloadFileRequest_StorageObject:
		return nil, storageV1.ErrorDownloadFailed("storageObject selector is not allowed for external callers, use fileId")

	case *storageV1.DownloadFileRequest_DownloadUrl:
		return nil, storageV1.ErrorDownloadFailed("downloadUrl selector is disabled")

	default:
		return nil, storageV1.ErrorDownloadFailed("unknown download selector")
	}
}
