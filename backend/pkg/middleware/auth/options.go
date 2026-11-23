package auth

import (
	"context"

	"github.com/go-kratos/kratos/v2/log"

	authenticationV1 "github.com/Mikdad-Force/Ghost/api/gen/go/authentication/service/v1"
)

// AccessTokenChecker defines the access token checking interface
type AccessTokenChecker interface {
	// IsValidAccessToken checks whether the access token is valid
	IsValidAccessToken(ctx context.Context, accessToken string, skipRedis bool) (valid bool, payload *authenticationV1.UserTokenPayload)

	// IsBlockedAccessToken checks whether the access token is blocked
	IsBlockedAccessToken(ctx context.Context, accessToken string) (blocked bool)
}

type AccessTokenCheckerFunc func(ctx context.Context, accessToken string, skipRedis bool) (bool, *authenticationV1.UserTokenPayload)

func (f AccessTokenCheckerFunc) IsValidAccessToken(ctx context.Context, accessToken string, skipRedis bool) (bool, *authenticationV1.UserTokenPayload) {
	return f(ctx, accessToken, skipRedis)
}

type AccessTokenBlockerFunc func(ctx context.Context, accessToken string) bool

func (f AccessTokenBlockerFunc) IsBlockedAccessToken(ctx context.Context, accessToken string) bool {
	return f(ctx, accessToken)
}

// composedChecker combines separate valid/block functions into one AccessTokenChecker
type composedChecker struct {
	valid   AccessTokenCheckerFunc
	blocker AccessTokenBlockerFunc
}

// NewAccessTokenCheckerFromFuncs constructs a composed checker
func NewAccessTokenCheckerFromFuncs(valid AccessTokenCheckerFunc, blocker AccessTokenBlockerFunc) AccessTokenChecker {
	return &composedChecker{
		valid:   valid,
		blocker: blocker,
	}
}

func (c *composedChecker) IsValidAccessToken(ctx context.Context, accessToken string, skipRedis bool) (bool, *authenticationV1.UserTokenPayload) {
	if c.valid == nil {
		// Consider valid by default (or return false as needed)
		return true, nil
	}
	return c.valid(ctx, accessToken, skipRedis)
}

func (c *composedChecker) IsBlockedAccessToken(ctx context.Context, accessToken string) bool {
	if c.blocker == nil {
		// Not blocked by default
		return false
	}
	return c.blocker(ctx, accessToken)
}

type options struct {
	log *log.Helper

	accessTokenChecker                AccessTokenChecker // access token checker
	enableCheckRefreshTokenExpiration bool               // whether to check refresh token expiration
	enableCheckScopes                 bool               // whether to check scopes

	enableAuthz bool // whether to enable authorization

	injectOperatorId bool
	injectTenantId   bool
	injectEnt        bool
	injectMetadata   bool
}

type Option func(*options)

// WithAccessTokenChecker sets the access token checker
func WithAccessTokenChecker(checker AccessTokenChecker) Option {
	return func(opts *options) {
		opts.accessTokenChecker = checker
	}
}

func WithAccessTokenCheckerFromFuncs(valid AccessTokenCheckerFunc, blocker AccessTokenBlockerFunc) Option {
	return func(opts *options) {
		opts.accessTokenChecker = NewAccessTokenCheckerFromFuncs(valid, blocker)
	}
}

func WithEnableCheckRefreshTokenExpiration(enable bool) Option {
	return func(opts *options) {
		opts.enableCheckRefreshTokenExpiration = enable
	}
}

// WithEnableCheckScopes sets whether to check scopes
func WithEnableCheckScopes(enable bool) Option {
	return func(opts *options) {
		opts.enableCheckScopes = enable
	}
}

// WithInjectOperatorId sets whether to inject the operator ID
func WithInjectOperatorId(enable bool) Option {
	return func(opts *options) {
		opts.injectOperatorId = enable
	}
}

// WithInjectTenantId sets whether to inject the tenant ID
func WithInjectTenantId(enable bool) Option {
	return func(opts *options) {
		opts.injectTenantId = enable
	}
}

// WithInjectEnt sets whether to inject the Ent client
func WithInjectEnt(enable bool) Option {
	return func(opts *options) {
		opts.injectEnt = enable
	}
}

// WithInjectMetadata sets whether to inject metadata
func WithInjectMetadata(enable bool) Option {
	return func(opts *options) {
		opts.injectMetadata = enable
	}
}

// WithEnableAuthority sets whether to enable authorization
func WithEnableAuthority(enable bool) Option {
	return func(opts *options) {
		opts.enableAuthz = enable
	}
}

// WithLogger sets the logger
func WithLogger(logger log.Logger) Option {
	return func(o *options) {
		o.log = log.NewHelper(log.With(logger, "module", "auth.middleware"))
	}
}
