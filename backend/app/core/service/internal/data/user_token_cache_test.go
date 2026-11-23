package data

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"

	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	authenticationV1 "github.com/Mikdad-Force/Ghost/api/gen/go/authentication/service/v1"
)

func TestUserTokenCache_BasicOperations(t *testing.T) {
	// start an in-memory Redis
	mr, err := miniredis.Run()
	assert.NoError(t, err)
	defer mr.Close()

	// construct a Redis client
	rdb := redis.NewClient(&redis.Options{
		Addr: mr.Addr(),
	})
	ctx := context.Background()

	// minimal bootstrap cfg for constructing a logger/context
	cfg := &conf.Bootstrap{
		Server: &conf.Server{
			Rest: &conf.Server_REST{
				Middleware: &conf.Middleware{
					Auth: &conf.Middleware_Auth{
						Method: "HS256",
						Key:    "some_api_key",
					},
				},
			},
		},
		Data: &conf.Data{
			Redis: &conf.Data_Redis{
				Addr: mr.Addr(),
			},
		},
	}
	bctx := bootstrap.NewContextWithParam(ctx, &conf.AppInfo{}, cfg, log.DefaultLogger)

	// use the current constructor
	repo := NewUserTokenCache(bctx, rdb)
	assert.NotNil(t, repo)

	clientType := authenticationV1.ClientType_app
	var userId uint32 = 123

	// used to receive the verification result, avoiding redeclaration from repeated short declarations
	var valid bool

	// access token flow: use jti as the field name
	jtiAccess := "jti-1"
	accessValue := "access_token_1"
	err = repo.AddAccessToken(ctx, clientType, userId, jtiAccess, accessValue, 0)
	assert.NoError(t, err)

	// Note: IsValidAccessToken currently checks field existence, so pass jti
	valid, err = repo.IsValidAccessToken(ctx, clientType, userId, jtiAccess, accessValue)
	assert.NoError(t, err)
	assert.True(t, valid)

	tokens := repo.GetAccessTokens(ctx, clientType, userId)
	assert.Contains(t, tokens, accessValue)

	// delete (also using jti as the field)
	err = repo.RevokeAccessToken(ctx, clientType, userId, jtiAccess)
	assert.NoError(t, err)

	valid, err = repo.IsValidAccessToken(ctx, clientType, userId, jtiAccess, accessValue)
	assert.NoError(t, err)
	assert.False(t, valid)

	// refresh token flow: use jti as the field name
	jtiRefresh := "rt-1"
	refreshValue := "refresh_token_1"
	err = repo.AddRefreshToken(ctx, clientType, userId, jtiRefresh, refreshValue, 0)
	assert.NoError(t, err)
	// correctly handle the (bool, error) return of IsValidRefreshToken
	valid, err = repo.IsValidRefreshToken(ctx, clientType, userId, jtiRefresh, refreshValue)
	assert.NoError(t, err)
	assert.True(t, valid)
	rfs := repo.GetRefreshTokens(ctx, clientType, userId)
	assert.Contains(t, rfs, refreshValue)

	err = repo.RevokeRefreshToken(ctx, clientType, userId, jtiRefresh)
	assert.NoError(t, err)
	valid, err = repo.IsValidRefreshToken(ctx, clientType, userId, jtiRefresh, refreshValue)
	assert.NoError(t, err)
	assert.False(t, valid)

	// blacklist (blocked token) flow
	blockJti := "jti-block"
	err = repo.AddBlockedAccessToken(ctx, blockJti, "test-reason", 0)
	assert.NoError(t, err)
	assert.True(t, repo.IsBlockedAccessToken(ctx, blockJti))

	err = repo.RevokeBlockedAccessToken(ctx, blockJti)
	assert.NoError(t, err)
	assert.False(t, repo.IsBlockedAccessToken(ctx, blockJti))

	// RevokeToken (clear all of a user's tokens); use AddTokenPair to add a pair
	pairJti := "pair-1"
	err = repo.AddTokenPair(ctx, clientType, userId, pairJti, "access2", "refresh2", 0, 0)
	assert.NoError(t, err)

	// confirm it has been added
	valid, err = repo.IsValidAccessToken(ctx, clientType, userId, pairJti, "access2")
	assert.NoError(t, err)
	assert.True(t, valid)

	valid, err = repo.IsValidRefreshToken(ctx, clientType, userId, pairJti, "refresh2")
	assert.NoError(t, err)
	assert.True(t, valid)

	// clear all tokens
	err = repo.RevokeToken(ctx, clientType, userId)
	assert.NoError(t, err)
	// confirm it is empty
	assert.Empty(t, repo.GetAccessTokens(ctx, clientType, userId))
	assert.Empty(t, repo.GetRefreshTokens(ctx, clientType, userId))

	// extra: confirm that setting expiry does not cause a panic (safety check)
	_ = repo.AddBlockedAccessToken(ctx, "tmp-jti", "r", 50*time.Millisecond)
}

func TestUserTokenCache_VerifyAndRevokeTokenPair(t *testing.T) {
	mr, err := miniredis.Run()
	assert.NoError(t, err)
	defer mr.Close()

	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	ctx := context.Background()

	cfg := &conf.Bootstrap{
		Server: &conf.Server{
			Rest: &conf.Server_REST{
				Middleware: &conf.Middleware{
					Auth: &conf.Middleware_Auth{Method: "HS256", Key: "some_api_key"},
				},
			},
		},
		Data: &conf.Data{Redis: &conf.Data_Redis{Addr: mr.Addr()}},
	}
	bctx := bootstrap.NewContextWithParam(ctx, &conf.AppInfo{}, cfg, log.DefaultLogger)
	repo := NewUserTokenCache(bctx, rdb)

	clientType := authenticationV1.ClientType_app
	var userId uint32 = 456
	jti := "jti-atomic"
	atVal := "access_atomic"
	rtVal := "refresh_atomic"

	// add a token pair
	err = repo.AddTokenPair(ctx, clientType, userId, jti, atVal, rtVal, 0, 0)
	assert.NoError(t, err)

	// first atomic verify-and-revoke: should succeed
	valid, err := repo.VerifyAndRevokeTokenPair(ctx, clientType, userId, jti, rtVal)
	assert.NoError(t, err)
	assert.True(t, valid, "First verification should succeed")

	// verify the old token pair was deleted
	valid, err = repo.IsValidAccessToken(ctx, clientType, userId, jti, atVal)
	assert.NoError(t, err)
	assert.False(t, valid, "Old access token should have been deleted")

	valid, err = repo.IsValidRefreshToken(ctx, clientType, userId, jti, rtVal)
	assert.NoError(t, err)
	assert.False(t, valid, "Old refresh token should have been deleted")

	// second atomic verify: should fail (already revoked)
	valid, err = repo.VerifyAndRevokeTokenPair(ctx, clientType, userId, jti, rtVal)
	assert.NoError(t, err)
	assert.False(t, valid, "A revoked token should not pass verification again")

	// case where the value does not match
	err = repo.AddTokenPair(ctx, clientType, userId, jti, atVal, rtVal, 0, 0)
	assert.NoError(t, err)

	valid, err = repo.VerifyAndRevokeTokenPair(ctx, clientType, userId, jti, "wrong_token")
	assert.NoError(t, err)
	assert.False(t, valid, "Verification should fail when values do not match")

	// verify the token was not deleted (because verification failed)
	valid, err = repo.IsValidRefreshToken(ctx, clientType, userId, jti, rtVal)
	assert.NoError(t, err)
	assert.True(t, valid, "Tokens should not be deleted when verification fails")
}
