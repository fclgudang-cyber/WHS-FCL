package viewer

import (
	"context"

	"github.com/tx7do/go-crud/viewer"
)

// SystemViewer describes a system-viewer.
type SystemViewer struct {
}

func NewSystemViewer() viewer.Context {
	return SystemViewer{}
}

func NewSystemViewerContext(ctx context.Context) context.Context {
	return viewer.WithContext(ctx, NewSystemViewer())
}

func (v SystemViewer) ShouldAudit() bool {
	return false
}

// UserID returns the current user ID.
func (v SystemViewer) UserID() uint64 {
	return 0
}

// TenantID returns the tenant ID.
func (v SystemViewer) TenantID() uint64 {
	return 0
}

// OrgUnitID returns the organization unit ID the current identity is attached to.
func (v SystemViewer) OrgUnitID() uint64 {
	return 0
}

// Permissions returns the permission list of the current Viewer (usable for fine-grained checks).
func (v SystemViewer) Permissions() []string {
	return []string{}
}

// Roles returns the role list of the current Viewer (optional, used for auditing or policies).
func (v SystemViewer) Roles() []string {
	return []string{}
}

// DataScope returns the data permission scope of the current identity (used for SQL assembly).
func (v SystemViewer) DataScope() []viewer.DataScope {
	return []viewer.DataScope{}
}

// TraceID returns the Trace ID of the current request (used for log tracing).
func (v SystemViewer) TraceID() string {
	return ""
}

// HasPermission checks whether the identity has permission for a given action/resource (e.g. "update:user").
func (v SystemViewer) HasPermission(action, resource string) bool {
	return true
}

// IsPlatformContext reports whether the current view is the platform admin view (tenant_id == 0).
func (v SystemViewer) IsPlatformContext() bool {
	return true
}

// IsTenantContext reports whether the current view is a tenant business view (tenant_id > 0).
func (v SystemViewer) IsTenantContext() bool {
	return false
}

// IsSystemContext reports whether this is a system background task.
func (v SystemViewer) IsSystemContext() bool {
	return true
}
