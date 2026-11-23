package logging

import (
	"context"
	"crypto/ecdsa"

	auditV1 "github.com/Mikdad-Force/Ghost/api/gen/go/audit/service/v1"
)

type WriteApiLogFunc func(ctx context.Context, data *auditV1.ApiAuditLog) error
type WriteLoginLogFunc func(ctx context.Context, data *auditV1.LoginAuditLog) error

type options struct {
	writeApiLogFunc   WriteApiLogFunc   // function to write API audit logs
	writeLoginLogFunc WriteLoginLogFunc // function to write login audit logs

	loginOperation  string // login operation name
	logoutOperation string // logout operation name

	ecPrivateKey *ecdsa.PrivateKey // private key (stored encrypted)
	ecPublicKey  *ecdsa.PublicKey  // public key (can be public)
}

type Option func(*options)

func WithWriteApiLogFunc(fnc WriteApiLogFunc) Option {
	return func(opts *options) {
		opts.writeApiLogFunc = fnc
	}
}

func WithWriteLoginLogFunc(fnc WriteLoginLogFunc) Option {
	return func(opts *options) {
		opts.writeLoginLogFunc = fnc
	}
}

func WithLoginOperation(operation string) Option {
	return func(opts *options) {
		opts.loginOperation = operation
	}
}

func WithLogoutOperation(operation string) Option {
	return func(opts *options) {
		opts.logoutOperation = operation
	}
}

func WithECPrivateKey(key *ecdsa.PrivateKey) Option {
	return func(opts *options) {
		opts.ecPrivateKey = key
	}
}

func WithECPublicKey(key *ecdsa.PublicKey) Option {
	return func(opts *options) {
		opts.ecPublicKey = key
	}
}
