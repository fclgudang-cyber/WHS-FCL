package mixin

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/mixin"

	"github.com/tx7do/go-crud/entgo/interceptor"
)

// SoftDeleteQuery registers a soft-delete query interceptor for the entity (injects deleted_at IS NULL).
//
// Only registers the interceptor; defines no fields — deleted_at is already provided by the TimeAt mixin, avoiding duplicate columns.
// Query-level interception only (no mutation hooks): all deletes in this project are hard deletes; soft-deleted rows can only come
// from manual SQL or legacy data, so query-level filtering is enough to keep them out of business reads.
//
// May only be added to entities that include TimeAt (i.e. have a deleted_at column); tables without that column (audit logs,
// order lines, move_line) must not use it, otherwise the injected predicate will cause SQL errors.
type SoftDeleteQuery struct {
	mixin.Schema
}

func (SoftDeleteQuery) Interceptors() []ent.Interceptor {
	return []ent.Interceptor{interceptor.SoftDeleteInterceptor()}
}
