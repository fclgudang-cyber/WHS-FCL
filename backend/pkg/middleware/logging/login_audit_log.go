package logging

import (
	"context"
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/go-kratos/kratos/v2/transport/http"
	"github.com/tx7do/go-utils/timeutil"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/proto"

	auditV1 "github.com/Mikdad-Force/Ghost/api/gen/go/audit/service/v1"

	appViewer "github.com/Mikdad-Force/Ghost/pkg/entgo/viewer"
)

type LoginAuditLogMiddleware struct {
	op *options
}

func NewLoginAuditLogMiddleware(op *options) *LoginAuditLogMiddleware {
	return &LoginAuditLogMiddleware{
		op: op,
	}
}

func (l *LoginAuditLogMiddleware) Name() string {
	return "LoginAuditLogMiddleware"
}

func (l *LoginAuditLogMiddleware) Handle(ctx context.Context, htr *http.Transport, middleErr error) {
	if l.op == nil {
		return
	}
	if htr == nil {
		return
	}

	if htr.Operation() != l.op.loginOperation && htr.Operation() != l.op.logoutOperation {
		return
	}

	// Get the status code and success flag
	_, reason, success := getStatusCode(middleErr)

	loginAuditLog := &auditV1.LoginAuditLog{}

	switch htr.Operation() {
	case l.op.loginOperation:
		loginAuditLog.ActionType = trans.Ptr(auditV1.LoginAuditLog_LOGIN)
	case l.op.logoutOperation:
		loginAuditLog.ActionType = trans.Ptr(auditV1.LoginAuditLog_LOGOUT)
	}

	clientIp := getClientRealIP(htr.Request())

	loginAuditLog.IpAddress = trans.Ptr(clientIp)
	loginAuditLog.CreatedAt = timeutil.TimeToTimestamppb(trans.Ptr(time.Now()))

	loginAuditLog.GeoLocation = fillGeoLocation(clientIp)

	if username, _ := extractUsernameFromRequest(htr.Request()); username != "" {
		loginAuditLog.Username = trans.Ptr(username)
	}

	ut := extractAuthToken(htr)
	if ut != nil {
		loginAuditLog.UserId = trans.Ptr(ut.UserId)
		loginAuditLog.TenantId = ut.TenantId
		if loginAuditLog.Username == nil {
			loginAuditLog.Username = ut.Username
		}
	}

	// User device information
	loginAuditLog.DeviceInfo = fillDeviceInfo(htr, ut)

	// Get the client ID
	loginAuditLog.RequestId = trans.Ptr(getRequestId(htr.Request()))

	loginAuditLog.FailureReason = trans.Ptr(reason)

	if success {
		loginAuditLog.Status = trans.Ptr(auditV1.LoginAuditLog_SUCCESS)
	} else {
		loginAuditLog.Status = trans.Ptr(auditV1.LoginAuditLog_FAILED)
	}

	// Compute the risk score and risk level
	riskScore := l.computeRiskScore(loginAuditLog)
	loginAuditLog.RiskScore = trans.Ptr(riskScore)
	loginAuditLog.RiskLevel = trans.Ptr(l.levelFromScore(riskScore))

	// Compute risk factors
	loginAuditLog.RiskFactors = l.computeRiskFactors(loginAuditLog)

	// Compute the hash and signature
	loginAuditLog.LogHash = trans.Ptr(l.hashLog(loginAuditLog))
	loginAuditLog.Signature = l.signature(loginAuditLog)

	// Write the log
	if l.op.writeLoginLogFunc != nil {
		ctx = appViewer.NewSystemViewerContext(ctx)
		_ = l.op.writeLoginLogFunc(ctx, loginAuditLog)
	}
}

// hashLog computes the SHA256 hash of the log (lowercase hexadecimal string)
// Rule: exclude the log_hash and signature fields, hash after deterministic Protobuf serialization
func (l *LoginAuditLogMiddleware) hashLog(loginAuditLog *auditV1.LoginAuditLog) string {
	if loginAuditLog == nil {
		return ""
	}

	loginAuditLog.LogHash = nil
	loginAuditLog.Signature = nil

	rawBytes, err := proto.Marshal(loginAuditLog)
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
func (l *LoginAuditLogMiddleware) signature(loginAuditLog *auditV1.LoginAuditLog) []byte {
	if loginAuditLog == nil || l.op.ecPrivateKey == nil {
		return nil
	}

	tenantID := loginAuditLog.GetTenantId()
	userID := loginAuditLog.GetUserId()
	username := loginAuditLog.GetUsername()
	logHash := loginAuditLog.GetLogHash()
	createdAt := loginAuditLog.GetCreatedAt()

	type signContent struct {
		TenantID uint32 `json:"tenant_id"`
		UserID   uint32 `json:"user_id"`
		Username string `json:"username"`
		Sec      int64  `json:"sec"`   // seconds of createdAt
		Nanos    int32  `json:"nanos"` // nanoseconds of createdAt
		LogHash  string `json:"log_hash"`
	}
	sc := signContent{
		TenantID: tenantID,
		UserID:   userID,
		Username: username,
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

	r, s, err := ecdsa.Sign(rand.Reader, l.op.ecPrivateKey, scHash[:])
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

// computeRiskScore computes the risk score of a login audit log (0-100)
func (l *LoginAuditLogMiddleware) computeRiskScore(loginAuditLog *auditV1.LoginAuditLog) uint32 {
	if loginAuditLog == nil {
		return 0
	}

	score := 0

	// Failed logins carry a higher weight
	if loginAuditLog.GetStatus() == auditV1.LoginAuditLog_FAILED {
		score += 50
	}

	// Increase risk when userId is missing (common for failed logins)
	if loginAuditLog.GetUserId() == 0 {
		if loginAuditLog.GetUsername() != "" {
			score += 10
		} else {
			score += 20
		}
	}

	// Increase risk when clientId is missing
	if di := loginAuditLog.GetDeviceInfo(); di == nil || di.GetClientId() == "" {
		score += 10
	}

	// Increase risk when the IP is empty; slightly reduce risk for internal IPs
	ip := loginAuditLog.GetIpAddress()
	if ip == "" {
		score += 5
	} else {
		if isPrivateIP(ip) {
			score -= 10
		}
	}

	// Clamp to 0-100
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}

	return uint32(score)
}

// levelFromScore maps risk_score to risk_level; thresholds can be adjusted as needed.
func (l *LoginAuditLogMiddleware) levelFromScore(score uint32) auditV1.LoginAuditLog_RiskLevel {
	// Common thresholds: 0-30 -> LOW; 31-70 -> MEDIUM; 71-100 -> HIGH
	switch {
	case score <= 30:
		return auditV1.LoginAuditLog_LOW
	case score <= 70:
		return auditV1.LoginAuditLog_MEDIUM
	default:
		return auditV1.LoginAuditLog_HIGH
	}
}

// Risk factor constant definitions
const (
	RiskFactorFailedLogin      = "FAILED_LOGIN"
	RiskFactorUnknownUser      = "UNKNOWN_USER"
	RiskFactorAnonymousLogin   = "ANONYMOUS_LOGIN"
	RiskFactorUnknownDevice    = "UNKNOWN_DEVICE"
	RiskFactorMfaFailed        = "MFA_FAILED"
	RiskFactorMfaUnverified    = "MFA_UNVERIFIED"
	RiskFactorIpMissing        = "IP_MISSING"
	RiskFactorInternalIP       = "INTERNAL_IP"
	RiskFactorExternalIP       = "EXTERNAL_IP"
	RiskFactorPasswordFailure  = "PASSWORD_FAILURE"
	RiskFactorMfaFailureReason = "MFA_FAILURE_REASON"
	RiskFactorNoSession        = "NO_SESSION"
	RiskFactorNoRequestID      = "NO_REQUEST_ID"
	RiskFactorHighRiskScore    = "HIGH_RISK_SCORE"
	RiskFactorMediumRiskScore  = "MEDIUM_RISK_SCORE"
	RiskFactorLowRiskScore     = "LOW_RISK_SCORE"
)

// computeRiskFactors returns a list of risk factors based on several LoginAuditLog fields using stateless heuristics (deduplicated and sorted).
func (l *LoginAuditLogMiddleware) computeRiskFactors(la *auditV1.LoginAuditLog) []string {
	if la == nil {
		return nil
	}

	set := map[string]struct{}{}
	add := func(s string) { set[s] = struct{}{} }

	// Login result
	if la.GetStatus() == auditV1.LoginAuditLog_FAILED {
		add(RiskFactorFailedLogin)
	}

	// user id / username
	if la.GetUserId() == 0 {
		if la.GetUsername() != "" {
			add(RiskFactorUnknownUser)
		} else {
			add(RiskFactorAnonymousLogin)
		}
	}

	// Device / client id
	if di := la.GetDeviceInfo(); di == nil || di.GetClientId() == "" {
		add(RiskFactorUnknownDevice)
	}

	// MFA status
	mfa := strings.ToUpper(strings.TrimSpace(la.GetMfaStatus()))
	if mfa != "" {
		if strings.Contains(mfa, "FAILED") {
			add(RiskFactorMfaFailed)
		}
		if strings.Contains(mfa, "UNVERIFIED") || strings.Contains(mfa, "UNVERIFY") {
			add(RiskFactorMfaUnverified)
		}
	}

	// IP / internal vs external determination
	ip := strings.TrimSpace(la.GetIpAddress())
	if ip == "" {
		add(RiskFactorIpMissing)
	} else {
		if isPrivateIP(ip) {
			add(RiskFactorInternalIP)
		} else {
			add(RiskFactorExternalIP)
		}
	}

	// Failure reason keywords
	if fr := strings.ToLower(strings.TrimSpace(la.GetFailureReason())); fr != "" {
		if strings.Contains(fr, "password") ||
			strings.Contains(fr, "pwd") ||
			strings.Contains(fr, "incorrect") {
			add(RiskFactorPasswordFailure)
		}
		if strings.Contains(fr, "mfa") {
			add(RiskFactorMfaFailureReason)
		}
	}

	// session / request id
	if la.GetSessionId() == "" {
		add(RiskFactorNoSession)
	}
	if la.GetRequestId() == "" {
		add(RiskFactorNoRequestID)
	}

	// Derived factors based on risk_score
	switch s := la.GetRiskScore(); {
	case s >= 71:
		add(RiskFactorHighRiskScore)
	case s >= 31:
		add(RiskFactorMediumRiskScore)
	default:
		if s > 0 {
			add(RiskFactorLowRiskScore)
		}
	}

	// Collect and return a slice in stable order
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
