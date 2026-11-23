package logging

import (
	"context"
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/url"

	"github.com/go-kratos/kratos/v2/transport/http"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/proto"

	auditV1 "github.com/Mikdad-Force/Ghost/api/gen/go/audit/service/v1"

	appViewer "github.com/Mikdad-Force/Ghost/pkg/entgo/viewer"
)

type ApiAuditLogMiddleware struct {
	op *options
}

func NewApiAuditLogMiddleware(op *options) *ApiAuditLogMiddleware {
	return &ApiAuditLogMiddleware{
		op: op,
	}
}

func (a *ApiAuditLogMiddleware) Name() string {
	return "ApiAuditLogMiddleware"
}

func (a *ApiAuditLogMiddleware) Handle(ctx context.Context, htr *http.Transport, middleErr error, latencyMs int64) {
	if htr.Operation() == a.op.loginOperation {
		return
	}

	apiAuditLog := &auditV1.ApiAuditLog{}

	clientIp := getClientRealIP(htr.Request())
	referer, _ := url.QueryUnescape(htr.RequestHeader().Get(HeaderKeyReferer))
	requestUri, _ := url.QueryUnescape(htr.Request().RequestURI)
	bodyBytes, _ := io.ReadAll(htr.Request().Body)

	apiAuditLog.HttpMethod = trans.Ptr(htr.Request().Method)
	apiAuditLog.ApiOperation = trans.Ptr(htr.Operation())
	apiAuditLog.Path = trans.Ptr(htr.PathTemplate())
	apiAuditLog.Referer = trans.Ptr(referer)
	apiAuditLog.IpAddress = trans.Ptr(clientIp)
	apiAuditLog.RequestId = trans.Ptr(getRequestId(htr.Request()))
	apiAuditLog.RequestUri = trans.Ptr(requestUri)
	apiAuditLog.RequestBody = trans.Ptr(string(bodyBytes))

	ut := extractAuthToken(htr)
	if ut != nil {
		apiAuditLog.UserId = trans.Ptr(ut.UserId)
		apiAuditLog.TenantId = ut.TenantId
		apiAuditLog.Username = ut.Username
	}

	// Geographic location
	apiAuditLog.GeoLocation = fillGeoLocation(clientIp)

	// User device information
	apiAuditLog.DeviceInfo = fillDeviceInfo(htr, ut)

	// Get the status code and success flag
	statusCode, reason, success := getStatusCode(middleErr)

	apiAuditLog.LatencyMs = trans.Ptr(uint32(latencyMs))
	apiAuditLog.StatusCode = trans.Ptr(statusCode)
	apiAuditLog.Reason = trans.Ptr(reason)
	apiAuditLog.Success = trans.Ptr(success)

	// Compute the hash and signature
	apiAuditLog.LogHash = trans.Ptr(a.hashLog(apiAuditLog))
	apiAuditLog.Signature = a.signature(apiAuditLog)

	// Write the log
	if a.op.writeApiLogFunc != nil {
		ctx = appViewer.NewSystemViewerContext(ctx)
		_ = a.op.writeApiLogFunc(ctx, apiAuditLog)
	}
}

// hashLog computes the SHA256 hash of the log (lowercase hexadecimal string)
// Rule: exclude the log_hash and signature fields, hash after deterministic Protobuf serialization
func (a *ApiAuditLogMiddleware) hashLog(apiAuditLog *auditV1.ApiAuditLog) string {
	if apiAuditLog == nil {
		return ""
	}

	apiAuditLog.LogHash = nil
	apiAuditLog.Signature = nil

	rawBytes, err := proto.Marshal(apiAuditLog)
	if err != nil {
		fmt.Printf("marshal log failed: %v\n", err)
		return ""
	}

	hash := sha256.Sum256(rawBytes)
	return hex.EncodeToString(hash[:])
}

// signature generates an ECDSA digital signature for the log
// Signed content: tenant_id + user_id + created_at (raw timestamp) + log_hash
// Returns: ECDSA signature bytes (r+s concatenated, DER format)
func (a *ApiAuditLogMiddleware) signature(apiAuditLog *auditV1.ApiAuditLog) []byte {
	if apiAuditLog == nil || a.op.ecPrivateKey == nil {
		return nil
	}

	tenantID := apiAuditLog.GetTenantId()
	userID := apiAuditLog.GetUserId()
	logHash := apiAuditLog.GetLogHash()
	createdAt := apiAuditLog.GetCreatedAt()

	type signContent struct {
		TenantID uint32 `json:"tenant_id"`
		UserID   uint32 `json:"user_id"`
		Sec      int64  `json:"sec"`   // seconds of createdAt
		Nanos    int32  `json:"nanos"` // nanoseconds of createdAt
		LogHash  string `json:"log_hash"`
	}
	sc := signContent{
		TenantID: tenantID,
		UserID:   userID,
		LogHash:  logHash,
	}
	if createdAt != nil {
		sc.Sec = createdAt.Seconds
		sc.Nanos = createdAt.Nanos
	}

	scBytes, err := json.Marshal(sc)
	if err != nil {
		fmt.Printf("marshal sign content failed: %v\n", err)
		return nil
	}

	scHash := sha256.Sum256(scBytes)

	r, s, err := ecdsa.Sign(rand.Reader, a.op.ecPrivateKey, scHash[:])
	if err != nil {
		fmt.Printf("ECDSA sign failed: %v\n", err)
		return nil
	}

	signBytes, err := encodeDER(r, s)
	if err != nil {
		fmt.Printf("encode DER failed: %v\n", err)
		return nil
	}

	return signBytes
}
