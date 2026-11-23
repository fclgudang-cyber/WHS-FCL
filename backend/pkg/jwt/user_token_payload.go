package jwt

import (
	"errors"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/golang-jwt/jwt/v5"
	"github.com/tx7do/go-utils/trans"

	authn "github.com/tx7do/kratos-authn/engine"

	authenticationV1 "github.com/Mikdad-Force/Ghost/api/gen/go/authentication/service/v1"
	identityV1 "github.com/Mikdad-Force/Ghost/api/gen/go/identity/service/v1"
)

const (
	ClaimFieldUserName  = authn.ClaimFieldSubject // username
	ClaimFieldUserID    = "uid"                   // user ID
	ClaimFieldTenantID  = "tid"                   // tenant ID
	ClaimFieldClientID  = "cid"                   // client ID
	ClaimFieldDeviceID  = "did"                   // device ID
	ClaimFieldRoleCodes = "roc"                   // role codes
	ClaimFieldDataScope = "ds"                    // data scope
	ClaimFieldOrgUnitID = "ouid"                  // org unit ID
)

const (
	// defaultTokenLeeway token time tolerance to avoid validation failures caused by clock skew
	defaultTokenLeeway = 60 * time.Second

	// DefaultTokenExpiration default token expiration: 2 hours
	DefaultTokenExpiration = 2 * time.Hour

	// DefaultRefreshTokenExpiration default refresh token expiration: 7 days
	DefaultRefreshTokenExpiration = 7 * 24 * time.Hour
)

// NewUserTokenPayload creates a user token
func NewUserTokenPayload(
	username string,
	userID uint32,
	tenantID uint32,
	orgUnitID *uint32,
	roleCodes []string,
	dataScope *identityV1.DataScope,
	clientID *string,
	deviceID *string,
) *authenticationV1.UserTokenPayload {
	return &authenticationV1.UserTokenPayload{
		Username:  trans.Ptr(username),
		UserId:    userID,
		TenantId:  trans.Ptr(tenantID),
		OrgUnitId: orgUnitID,
		Roles:     roleCodes,
		ClientId:  clientID,
		DeviceId:  deviceID,
		DataScope: dataScope,
	}
}

// NewUserTokenAuthClaims creates user token authentication claims
func NewUserTokenAuthClaims(
	tokenPayload *authenticationV1.UserTokenPayload,
	expirationTime *time.Time,
) *authn.AuthClaims {
	authClaims := authn.AuthClaims{
		ClaimFieldUserName:       tokenPayload.GetUsername(),
		ClaimFieldUserID:         tokenPayload.GetUserId(),
		ClaimFieldTenantID:       tokenPayload.GetTenantId(),
		authn.ClaimFieldIssuedAt: time.Now().Unix(),
	}

	if expirationTime != nil {
		authClaims[authn.ClaimFieldExpirationTime] = expirationTime.Unix()
	}

	if tokenPayload.Jti != nil {
		authClaims[authn.ClaimFieldJwtID] = tokenPayload.GetJti()
	}

	if len(tokenPayload.Roles) > 0 {
		authClaims[ClaimFieldRoleCodes] = tokenPayload.Roles
	}
	if tokenPayload.DeviceId != nil {
		authClaims[ClaimFieldDeviceID] = tokenPayload.GetDeviceId()
	}
	if tokenPayload.ClientId != nil {
		authClaims[ClaimFieldClientID] = tokenPayload.GetClientId()
	}

	if tokenPayload.DataScope != nil {
		authClaims[ClaimFieldDataScope] = tokenPayload.GetDataScope().String()
	}
	if tokenPayload.OrgUnitId != nil {
		authClaims[ClaimFieldOrgUnitID] = tokenPayload.GetOrgUnitId()
	}

	return &authClaims
}

// NewUserTokenPayloadWithClaims creates a user token from authentication claims
func NewUserTokenPayloadWithClaims(claims *authn.AuthClaims) (*authenticationV1.UserTokenPayload, error) {
	payload := &authenticationV1.UserTokenPayload{}

	sub, err := claims.GetSubject()
	if err != nil {
		log.Errorf("GetSubject failed: %v", err)
	}
	if sub != "" {
		payload.Username = trans.Ptr(sub)
	}

	jti, err := claims.GetJwtID()
	if err != nil {
		log.Errorf("GetJwtID failed: %v", err)
	}
	if jti != "" {
		payload.Jti = trans.Ptr(jti)
	}

	userId, err := claims.GetUint32(ClaimFieldUserID)
	if err != nil {
		log.Errorf("GetUint32 ClaimFieldUserID failed: %v", err)
	}
	if userId != 0 {
		payload.UserId = userId
	}

	tenantId, err := claims.GetUint32(ClaimFieldTenantID)
	if err != nil {
		log.Errorf("GetUint32 ClaimFieldTenantID failed: %v", err)
	}
	if tenantId != 0 {
		payload.TenantId = trans.Ptr(tenantId)
	}

	clientId, err := claims.GetString(ClaimFieldClientID)
	if err != nil {
		log.Errorf("GetString ClaimFieldClientID failed: %v", err)
	}
	if clientId != "" {
		payload.ClientId = trans.Ptr(clientId)
	}

	deviceId, err := claims.GetString(ClaimFieldDeviceID)
	if err != nil {
		log.Errorf("GetString ClaimFieldDeviceID failed: %v", err)
	}
	if deviceId != "" {
		payload.DeviceId = trans.Ptr(deviceId)
	}

	roleCodes, err := claims.GetStrings(ClaimFieldRoleCodes)
	if err != nil {
		log.Errorf("GetStrings ClaimFieldRoleCodes failed: %v", err)
	}
	if roleCodes != nil {
		payload.Roles = roleCodes
	}

	dataScope, err := claims.GetString(ClaimFieldDataScope)
	if err != nil {
		log.Errorf("GetString ClaimFieldDataScope failed: %v", err)
	}
	if dataScope != "" {
		v, ok := identityV1.DataScope_value[dataScope]
		if ok {
			payload.DataScope = trans.Ptr(identityV1.DataScope(v))
		}
	}

	orgUnitID, err := claims.GetUint32(ClaimFieldOrgUnitID)
	if err != nil {
		log.Errorf("GetUint32 ClaimFieldOrgUnitID failed: %v", err)
	}
	if orgUnitID != 0 {
		payload.OrgUnitId = trans.Ptr(orgUnitID)
	}

	return payload, nil
}

// NewUserTokenPayloadWithJwtMapClaims creates a user token from JWT MapClaims
func NewUserTokenPayloadWithJwtMapClaims(claims jwt.MapClaims) (*authenticationV1.UserTokenPayload, error) {
	payload := &authenticationV1.UserTokenPayload{}

	sub, err := claims.GetSubject()
	if err != nil {
		log.Errorf("GetSubject failed: %v", err)
	}
	if sub != "" {
		payload.Username = trans.Ptr(sub)
	}

	// Note: this function is called by the audit logging middleware's extractAuthToken,
	// which only parses the token without verifying its signature. An attacker can craft a
	// malicious token with an invalid signature but valid structure; if a claim's value type
	// is wrong (e.g., a numeric field filled with a string), a bare type assertion would
	// panic and crash the middleware. Therefore all assertions must use the ,ok form and
	// skip a field on type mismatch instead of panicking.
	if userId, ok := claims[ClaimFieldUserID].(float64); ok {
		payload.UserId = uint32(userId)
	}

	if tenantId, ok := claims[ClaimFieldTenantID].(float64); ok {
		payload.TenantId = trans.Ptr(uint32(tenantId))
	}

	if clientId, ok := claims[ClaimFieldClientID].(string); ok {
		payload.ClientId = trans.Ptr(clientId)
	}

	if deviceId, ok := claims[ClaimFieldDeviceID].(string); ok {
		payload.DeviceId = trans.Ptr(deviceId)
	}

	if dataScope, ok := claims[ClaimFieldDataScope].(string); ok {
		if v, ok2 := identityV1.DataScope_value[dataScope]; ok2 {
			payload.DataScope = trans.Ptr(identityV1.DataScope(v))
		}
	}

	if orgUnitID, ok := claims[ClaimFieldOrgUnitID].(float64); ok {
		payload.OrgUnitId = trans.Ptr(uint32(orgUnitID))
	}

	roleCodes, _ := claims[ClaimFieldRoleCodes]
	if roleCodes != nil {
		switch itf := roleCodes.(type) {
		case []interface{}:
			for _, rc := range itf {
				if s, ok := rc.(string); ok {
					payload.Roles = append(payload.Roles, s)
				}
			}

		case []string:
			payload.Roles = itf

		default:
			return nil, errors.New("invalid roleCodes type")
		}
	}

	return payload, nil
}

// IsTokenExpired checks whether a token has expired
func IsTokenExpired(claims *authn.AuthClaims) bool {
	if claims == nil {
		return true
	}

	exp, _ := claims.GetExpirationTime()
	if exp == nil {
		// Without an exp claim, the token is not considered expired (preserves original behavior)
		return false
	}

	now := time.Now().UTC()
	return now.After(exp.Time.UTC().Add(defaultTokenLeeway))
}

// IsTokenNotValidYet checks whether a token is not yet valid
func IsTokenNotValidYet(claims *authn.AuthClaims) bool {
	if claims == nil {
		return true
	}

	nbf, _ := claims.GetNotBefore()
	if nbf == nil {
		// Without an nbf claim, the token is not considered not-yet-valid
		return false
	}

	now := time.Now().UTC()
	return now.Add(defaultTokenLeeway).Before(nbf.Time.UTC())
}
