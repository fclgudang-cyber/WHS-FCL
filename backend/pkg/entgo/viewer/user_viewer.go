package viewer

import (
	identityV1 "github.com/Mikdad-Force/Ghost/api/gen/go/identity/service/v1"

	"github.com/tx7do/go-crud/viewer"
)

// UserViewer describes a user-viewer.
type UserViewer struct {
	uid         uint64
	tid         uint64
	ouid        uint64
	dataScopes  []viewer.DataScope
	roles       []string
	permissions []string
	traceID     string
}

func NewUserViewer(
	uid uint64,
	tid uint64,
	ouid uint64,
	traceID string,
	dataScope identityV1.DataScope,
) viewer.Context {
	uv := UserViewer{
		uid:        uid,
		tid:        tid,
		ouid:       ouid,
		dataScopes: []viewer.DataScope{ConvertDataScope(dataScope)},
		traceID:    traceID,
	}
	return uv
}

func NewUserViewerWithDataScopes(
	uid uint64,
	tid uint64,
	ouid uint64,
	traceID string,
	dataScopes []viewer.DataScope,
) viewer.Context {
	uv := UserViewer{
		uid:        uid,
		tid:        tid,
		ouid:       ouid,
		dataScopes: dataScopes,
		traceID:    traceID,
	}
	return uv
}

// UserID returns the current user ID
func (v UserViewer) UserID() uint64 {
	return v.uid
}

// TenantID returns the tenant ID
func (v UserViewer) TenantID() uint64 {
	return v.tid
}

// OrgUnitID returns the org unit ID attached to the current identity
func (v UserViewer) OrgUnitID() uint64 {
	return v.ouid
}

// Permissions returns the current viewer's permission list (for fine-grained checks)
func (v UserViewer) Permissions() []string {
	return v.permissions
}

// Roles returns the current viewer's role list (optional, for auditing or policy)
func (v UserViewer) Roles() []string {
	return v.roles
}

// DataScope returns the current identity's data scope (used for SQL construction)
func (v UserViewer) DataScope() []viewer.DataScope {
	return v.dataScopes
}

// TraceID returns the current request's trace ID (for log tracking)
func (v UserViewer) TraceID() string {
	return v.traceID
}

// HasPermission checks whether a permission on an action/resource is held (e.g., "update:user")
func (v UserViewer) HasPermission(_, _ string) bool {
	return false
}

// IsPlatformContext reports whether the current context is the platform admin view (tenant_id == 0)
func (v UserViewer) IsPlatformContext() bool {
	return v.tid == 0
}

// IsTenantContext reports whether the current context is the tenant business view (tenant_id > 0)
func (v UserViewer) IsTenantContext() bool {
	return v.tid > 0
}

// IsSystemContext reports whether this is a system background task
func (v UserViewer) IsSystemContext() bool {
	return false
}

// ShouldAudit returns whether an audit log should be recorded (for quick checks in middleware/hooks)
func (v UserViewer) ShouldAudit() bool {
	return false
}

func ConvertDataScope(dataScope identityV1.DataScope) viewer.DataScope {
	switch dataScope {
	case identityV1.DataScope_ALL:
		return viewer.DataScope{
			ScopeType: viewer.ScopeTypeAll,
		}
	case identityV1.DataScope_UNIT_ONLY, identityV1.DataScope_UNIT_AND_CHILD:
		return viewer.DataScope{
			ScopeType: viewer.ScopeTypeUnit,
		}
	case identityV1.DataScope_SELF:
		return viewer.DataScope{
			ScopeType: viewer.ScopeTypeSelf,
		}
	default:
		return viewer.DataScope{
			ScopeType: viewer.ScopeTypeNone,
		}
	}
}
