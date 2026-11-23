package viewer

import (
	"context"

	"github.com/tx7do/go-crud/viewer"
)

// AnonymousTenantViewer describes an anonymous visitor who is not logged in but whose tenant has been resolved.
//
// Injected by the app BFF's ent middleware on whitelisted (public) requests, after
// resolving tenant_id from the request Host. Key differences from SystemViewer:
//   - TenantID() returns the resolved real tenant_id (>0), so explicit maybeTenantFromViewer
//     queries are isolated by tenant instead of returning empty/401 when no tenant is available.
//   - IsSystemContext()==false, so the ent TenantPrivacy rule is no longer bypassed and
//     filtering is isolated by tenant (closing the cross-tenant visibility hole of SystemViewer).
//   - UserID()/OrgUnitID()==0, HasPermission()==false, DataScope()==[]:
//     no write permissions and no personal identity; can only read public data of its own tenant.
//
// If resolution fails (e.g., Host has no configured domain), this viewer is not used as a
// fallback; the middleware injects viewer.NewNoopContext instead (fail-closed).
type AnonymousTenantViewer struct {
	tid     uint64
	traceID string
}

// NewAnonymousTenantViewer constructs a read-only anonymous viewer bound to the given tenant.
func NewAnonymousTenantViewer(tid uint64, traceID string) viewer.Context {
	return AnonymousTenantViewer{tid: tid, traceID: traceID}
}

// NewAnonymousTenantViewerContext constructs an anonymous viewer bound to the given tenant
// and injects it into the context, for system background tasks that need tenant-isolated
// writes/reads (e.g., seeding demo data: first create the tenant as SystemViewer, then
// switch to that tenant scope to seed domain data).
func NewAnonymousTenantViewerContext(ctx context.Context, tid uint32, traceID string) context.Context {
	return viewer.WithContext(ctx, NewAnonymousTenantViewer(uint64(tid), traceID))
}

// UserID returns the current user ID (an anonymous visitor has no user identity)
func (v AnonymousTenantViewer) UserID() uint64 {
	return 0
}

// TenantID returns the resolved tenant ID
func (v AnonymousTenantViewer) TenantID() uint64 {
	return v.tid
}

// OrgUnitID returns the org unit ID attached to the current identity (none for anonymous)
func (v AnonymousTenantViewer) OrgUnitID() uint64 {
	return 0
}

// Permissions returns the current viewer's permission list (anonymous has none)
func (v AnonymousTenantViewer) Permissions() []string {
	return []string{}
}

// Roles returns the current viewer's role list (anonymous has none)
func (v AnonymousTenantViewer) Roles() []string {
	return []string{}
}

// DataScope returns the current identity's data scope (none for anonymous)
func (v AnonymousTenantViewer) DataScope() []viewer.DataScope {
	return []viewer.DataScope{}
}

// TraceID returns the current request's trace ID (for log tracking)
func (v AnonymousTenantViewer) TraceID() string {
	return v.traceID
}

// HasPermission checks whether a permission on an action/resource is held (always denied for anonymous)
func (v AnonymousTenantViewer) HasPermission(_, _ string) bool {
	return false
}

// IsPlatformContext reports whether the current context is the platform admin view (false for anonymous)
func (v AnonymousTenantViewer) IsPlatformContext() bool {
	return false
}

// IsTenantContext reports whether the current context is the tenant business view (true when a tenant was resolved)
func (v AnonymousTenantViewer) IsTenantContext() bool {
	return v.tid > 0
}

// IsSystemContext reports whether this is a system background task (false for anonymous)
func (v AnonymousTenantViewer) IsSystemContext() bool {
	return false
}

// ShouldAudit returns whether an audit log should be recorded
func (v AnonymousTenantViewer) ShouldAudit() bool {
	return false
}
