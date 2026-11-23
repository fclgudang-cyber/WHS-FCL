package data

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/redis/go-redis/v9"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	authenticationV1 "github.com/Mikdad-Force/Ghost/api/gen/go/authentication/service/v1"
)

const (
	ProjectPrefix = "ghost_wms:"

	// AccessTokenKeyFormat access token key prefix format at:{ct}:{uid}
	AccessTokenKeyFormat = ProjectPrefix + "at:%d:%d"
	// AccessTokenFieldKeyFormat access token key format (with jti) at:{ct}:{uid}:{jti}
	AccessTokenFieldKeyFormat = ProjectPrefix + "at:%d:%d:%s"

	// RefreshTokenKeyFormat refresh token key prefix format rt:{ct}:{uid}
	RefreshTokenKeyFormat = ProjectPrefix + "rt:%d:%d"
	// RefreshTokenFieldKeyFormat refresh token key format (with jti) rt:{ct}:{uid}:{jti}
	RefreshTokenFieldKeyFormat = ProjectPrefix + "rt:%d:%d:%s"

	// BlacklistKeyFormat access token blacklist key format bl:{jti}
	BlacklistKeyFormat = ProjectPrefix + "bl:%s"

	// scanCount hint for the number of keys returned per SCAN (advisory only, not enforced)
	scanCount = 100
)

// verifyAndRevokeRefreshTokenScript Lua script that atomically verifies and revokes a refresh token.
// perform "verify RT → delete RT → delete AT" in a single Redis call to avoid TOCTOU races.
// Note: after migrating to String keys, rtKey/atKey are full keys including jti and use GET/DEL operations.
// Return value: 1 = verification succeeded, 0 = token not found or value mismatch
var verifyAndRevokeRefreshTokenScript = redis.NewScript(`
	local rtKey = KEYS[1]
	local atKey = KEYS[2]
	local refreshToken = ARGV[1]

	local stored = redis.call('GET', rtKey)
	if not stored or stored ~= refreshToken then
		return 0
	end

	redis.call('DEL', rtKey)
	redis.call('DEL', atKey)
	return 1
`)

// UserTokenCache user token cache
type UserTokenCache struct {
	log *log.Helper
	rdb *redis.Client
}

func NewUserTokenCache(ctx *bootstrap.Context, rdb *redis.Client) *UserTokenCache {
	utc := &UserTokenCache{
		rdb: rdb,
		log: ctx.NewLoggerHelper("user-token/cache/core-service"),
	}
	return utc
}

// AddTokenPair add a token pair
func (r *UserTokenCache) AddTokenPair(
	ctx context.Context,
	clientType authenticationV1.ClientType,
	userId uint32,
	jti string,
	accessToken string,
	refreshToken string,
	accessTokenExpires time.Duration,
	refreshTokenExpires time.Duration,
) error {
	var err error
	pipe := r.rdb.TxPipeline()

	atKey := r.makeAccessTokenFieldKey(clientType, userId, jti)
	pipe.Set(ctx, atKey, accessToken, accessTokenExpires)

	rtKey := r.makeRefreshTokenFieldKey(clientType, userId, jti)
	pipe.Set(ctx, rtKey, refreshToken, refreshTokenExpires)

	_, err = pipe.Exec(ctx)

	return err
}

// AddAccessToken add an access token
func (r *UserTokenCache) AddAccessToken(
	ctx context.Context,
	clientType authenticationV1.ClientType,
	userId uint32,
	jti string,
	accessToken string,
	expires time.Duration,
) error {
	key := r.makeAccessTokenFieldKey(clientType, userId, jti)
	return r.set(ctx, key, accessToken, expires)
}

// AddRefreshToken add a refresh token
func (r *UserTokenCache) AddRefreshToken(
	ctx context.Context,
	clientType authenticationV1.ClientType,
	userId uint32,
	jti string,
	refreshToken string,
	expires time.Duration,
) error {
	key := r.makeRefreshTokenFieldKey(clientType, userId, jti)
	return r.set(ctx, key, refreshToken, expires)
}

// AddBlockedAccessToken add a blocked access token
func (r *UserTokenCache) AddBlockedAccessToken(ctx context.Context, jti string, reason string, expires time.Duration) error {
	key := r.makeBlacklistKey(jti)
	return r.set(ctx, key, reason, expires)
}

// GetAccessTokens get access tokens
func (r *UserTokenCache) GetAccessTokens(ctx context.Context, clientType authenticationV1.ClientType, userId uint32) []string {
	pattern := r.makeAccessTokenKey(clientType, userId) + ":*"
	return r.scanValues(ctx, pattern)
}

// GetRefreshTokens get refresh tokens
func (r *UserTokenCache) GetRefreshTokens(ctx context.Context, clientType authenticationV1.ClientType, userId uint32) []string {
	pattern := r.makeRefreshTokenKey(clientType, userId) + ":*"
	return r.scanValues(ctx, pattern)
}

// RevokeToken remove all tokens
func (r *UserTokenCache) RevokeToken(ctx context.Context, clientType authenticationV1.ClientType, userId uint32) error {
	var err error
	if err = r.RevokeUserAllAccessToken(ctx, clientType, userId); err != nil {
		r.log.Errorf("remove user access token failed: [%v]", err)
	}

	if err = r.RevokeUserAllRefreshToken(ctx, clientType, userId); err != nil {
		r.log.Errorf("remove user refresh token failed: [%v]", err)
	}

	return err
}

func (r *UserTokenCache) RevokeTokenByJti(ctx context.Context, clientType authenticationV1.ClientType, userId uint32, jti string) error {
	var err error
	if err = r.RevokeAccessToken(ctx, clientType, userId, jti); err != nil {
		r.log.Errorf("remove user access token failed: [%v]", err)
	}

	if err = r.RevokeRefreshToken(ctx, clientType, userId, jti); err != nil {
		r.log.Errorf("remove user refresh token failed: [%v]", err)
	}

	return err
}

// RevokeAccessToken remove an access token
func (r *UserTokenCache) RevokeAccessToken(
	ctx context.Context,
	clientType authenticationV1.ClientType,
	userId uint32,
	jti string,
) error {
	key := r.makeAccessTokenFieldKey(clientType, userId, jti)
	return r.del(ctx, key)
}

// RevokeRefreshToken remove a refresh token
func (r *UserTokenCache) RevokeRefreshToken(
	ctx context.Context,
	clientType authenticationV1.ClientType,
	userId uint32,
	jti string,
) error {
	key := r.makeRefreshTokenFieldKey(clientType, userId, jti)
	return r.del(ctx, key)
}

// RevokeBlockedAccessToken revoke a blocked access token
func (r *UserTokenCache) RevokeBlockedAccessToken(ctx context.Context, jti string) error {
	key := r.makeBlacklistKey(jti)
	return r.del(ctx, key)
}

// IsValidAccessToken whether an access token is valid
func (r *UserTokenCache) IsValidAccessToken(
	ctx context.Context,
	clientType authenticationV1.ClientType,
	userId uint32,
	jti string,
	uploadedToken string,
) (bool, error) {
	key := r.makeAccessTokenFieldKey(clientType, userId, jti)

	storedToken, err := r.rdb.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return false, nil // token does not exist or has expired
	}

	if storedToken != uploadedToken {
		return false, nil
	}

	return true, nil
}

func (r *UserTokenCache) IsExistAccessTokenByJti(
	ctx context.Context,
	clientType authenticationV1.ClientType,
	userId uint32,
	jti string,
) (bool, error) {
	key := r.makeAccessTokenFieldKey(clientType, userId, jti)

	_, err := r.rdb.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return false, nil // token does not exist or has expired
	}

	return true, nil
}

// IsExistAccessToken whether an access token exists
func (r *UserTokenCache) IsExistAccessToken(
	ctx context.Context,
	clientType authenticationV1.ClientType,
	userId uint32,
	uploadedToken string,
) (exist bool, jti string, err error) {
	pattern := r.makeAccessTokenKey(clientType, userId) + ":*"
	return r.scanFindValue(ctx, pattern, uploadedToken)
}

// IsExistRefreshToken whether a refresh token exists
func (r *UserTokenCache) IsExistRefreshToken(
	ctx context.Context,
	clientType authenticationV1.ClientType,
	userId uint32,
	uploadedToken string,
) (exist bool, jti string, err error) {
	pattern := r.makeRefreshTokenKey(clientType, userId) + ":*"
	return r.scanFindValue(ctx, pattern, uploadedToken)
}

// IsValidRefreshToken whether a refresh token is valid
func (r *UserTokenCache) IsValidRefreshToken(
	ctx context.Context,
	clientType authenticationV1.ClientType,
	userId uint32,
	jti string,
	uploadedToken string,
) (bool, error) {
	key := r.makeRefreshTokenFieldKey(clientType, userId, jti)

	storedToken, err := r.rdb.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return false, nil // token does not exist or has expired
	}

	if storedToken != uploadedToken {
		return false, nil
	}

	return true, nil
}

// IsBlockedAccessToken whether an access token is blocked
func (r *UserTokenCache) IsBlockedAccessToken(ctx context.Context, jti string) bool {
	key := r.makeBlacklistKey(jti)
	return r.exists(ctx, key)
}

// RevokeUserAllAccessToken delete access tokens
func (r *UserTokenCache) RevokeUserAllAccessToken(
	ctx context.Context,
	clientType authenticationV1.ClientType,
	userId uint32,
) error {
	pattern := r.makeAccessTokenKey(clientType, userId) + ":*"
	return r.delByPattern(ctx, pattern)
}

// RevokeUserAllRefreshToken delete refresh tokens
func (r *UserTokenCache) RevokeUserAllRefreshToken(
	ctx context.Context,
	clientType authenticationV1.ClientType,
	userId uint32,
) error {
	pattern := r.makeRefreshTokenKey(clientType, userId) + ":*"
	return r.delByPattern(ctx, pattern)
}

// VerifyAndRevokeTokenPair atomically verify and revoke a refresh token and its associated access token.
// use a Lua script to guarantee the atomicity of "verify → delete", avoiding TOCTOU race conditions.
// returning (true, nil) means the refresh token was valid and the old token pair was successfully revoked.
func (r *UserTokenCache) VerifyAndRevokeTokenPair(
	ctx context.Context,
	clientType authenticationV1.ClientType,
	userId uint32,
	jti string,
	refreshToken string,
) (bool, error) {
	rtKey := r.makeRefreshTokenFieldKey(clientType, userId, jti)
	atKey := r.makeAccessTokenFieldKey(clientType, userId, jti)

	result, err := verifyAndRevokeRefreshTokenScript.Run(ctx, r.rdb, []string{rtKey, atKey}, refreshToken).Int64()
	if err != nil {
		r.log.Errorf("verifyAndRevokeTokenPair failed for user [%d] jti [%s]: %v", userId, jti, err)
		return false, err
	}

	return result == 1, nil
}

// ==============================
// key generation
// ==============================

// makeAccessTokenKey generate an access token key prefix at:{ct}:{uid} (for SCAN matching)
func (r *UserTokenCache) makeAccessTokenKey(clientType authenticationV1.ClientType, userId uint32) string {
	return fmt.Sprintf(AccessTokenKeyFormat, clientType.Number(), userId)
}

// makeAccessTokenFieldKey generate an access token key (with jti) at:{ct}:{uid}:{jti}
func (r *UserTokenCache) makeAccessTokenFieldKey(clientType authenticationV1.ClientType, userId uint32, jti string) string {
	return fmt.Sprintf(AccessTokenFieldKeyFormat, clientType.Number(), userId, jti)
}

// makeRefreshTokenKey generate a refresh token key prefix rt:{ct}:{uid} (for SCAN matching)
func (r *UserTokenCache) makeRefreshTokenKey(clientType authenticationV1.ClientType, userId uint32) string {
	return fmt.Sprintf(RefreshTokenKeyFormat, clientType.Number(), userId)
}

// makeRefreshTokenFieldKey generate a refresh token key (with jti) rt:{ct}:{uid}:{jti}
func (r *UserTokenCache) makeRefreshTokenFieldKey(clientType authenticationV1.ClientType, userId uint32, jti string) string {
	return fmt.Sprintf(RefreshTokenFieldKeyFormat, clientType.Number(), userId, jti)
}

// makeBlacklistKey generate a blacklist key
func (r *UserTokenCache) makeBlacklistKey(jti string) string {
	return fmt.Sprintf(BlacklistKeyFormat, jti)
}

// ==============================
// basic String operations (used by the blacklist, etc.)
// ==============================

func (r *UserTokenCache) set(ctx context.Context, key string, value string, expires time.Duration) error {
	if err := r.rdb.Set(ctx, key, value, expires).Err(); err != nil {
		r.log.Errorf("set key[%s] value[%s] failed: %v", key, value, err)
		return err
	}
	return nil
}

func (r *UserTokenCache) get(ctx context.Context, key string) string {
	result, err := r.rdb.Get(ctx, key).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return ""
		}

		r.log.Errorf("get key[%s] failed: %v", key, err)
		return ""
	}
	return result
}

// del delete a key
func (r *UserTokenCache) del(ctx context.Context, key string) error {
	if err := r.rdb.Del(ctx, key).Err(); err != nil {
		r.log.Errorf("del key[%s] failed: %v", key, err)
		return err
	}
	return nil
}

func (r *UserTokenCache) exists(ctx context.Context, key string) bool {
	n, err := r.rdb.Exists(ctx, key).Result()
	if err != nil {
		r.log.Errorf("exists key[%s] failed: %v", key, err)
		return false
	}
	return n > 0
}

// ==============================
// SCAN-based batch operations (replacing the former Hash operations)
// ==============================

// scanKeys iterate over all keys matching a pattern using SCAN.
// handle cursor iteration correctly until the cursor is zero, avoiding omissions.
func (r *UserTokenCache) scanKeys(ctx context.Context, pattern string) ([]string, error) {
	var keys []string
	var cursor uint64
	var err error

	for {
		var batch []string
		batch, cursor, err = r.rdb.Scan(ctx, cursor, pattern, scanCount).Result()
		if err != nil {
			r.log.Errorf("scan pattern[%s] failed: %v", pattern, err)
			return nil, err
		}

		keys = append(keys, batch...)

		if cursor == 0 {
			break
		}
	}

	return keys, nil
}

// scanValues get the values of all keys matching a pattern.
func (r *UserTokenCache) scanValues(ctx context.Context, pattern string) []string {
	keys, err := r.scanKeys(ctx, pattern)
	if err != nil || len(keys) == 0 {
		return []string{}
	}

	values, err := r.rdb.MGet(ctx, keys...).Result()
	if err != nil {
		r.log.Errorf("mget pattern[%s] failed: %v", pattern, err)
		return []string{}
	}

	var result []string
	for _, v := range values {
		if v == nil {
			continue // key has expired
		}
		if s, ok := v.(string); ok {
			result = append(result, s)
		}
	}

	return result
}

// scanFindValue find, among all keys matching a pattern, the key whose value equals target and return its jti.
// for the "reverse-lookup jti by token value" scenario (e.g. blacklist operations).
func (r *UserTokenCache) scanFindValue(ctx context.Context, pattern string, target string) (bool, string, error) {
	keys, err := r.scanKeys(ctx, pattern)
	if err != nil {
		return false, "", err
	}
	if len(keys) == 0 {
		return false, "", nil
	}

	values, err := r.rdb.MGet(ctx, keys...).Result()
	if err != nil {
		r.log.Errorf("mget pattern[%s] failed: %v", pattern, err)
		return false, "", err
	}

	for i, v := range values {
		if s, ok := v.(string); ok && s == target {
			return true, r.extractJtiFromKey(keys[i]), nil
		}
	}

	return false, "", nil
}

// delByPattern delete all keys matching a pattern.
// use SCAN + DEL to avoid blocking Redis (do not use KEYS).
func (r *UserTokenCache) delByPattern(ctx context.Context, pattern string) error {
	keys, err := r.scanKeys(ctx, pattern)
	if err != nil {
		return err
	}
	if len(keys) == 0 {
		return nil
	}

	if err := r.rdb.Del(ctx, keys...).Err(); err != nil {
		r.log.Errorf("del by pattern[%s] failed: %v", pattern, err)
		return err
	}

	return nil
}

// extractJtiFromKey extract the last segment jti from a key at:{ct}:{uid}:{jti}.
func (r *UserTokenCache) extractJtiFromKey(key string) string {
	parts := strings.Split(key, ":")
	if len(parts) == 0 {
		return ""
	}
	return parts[len(parts)-1]
}
