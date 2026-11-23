package constants

// UserTenantRelationType user-tenant relationship type, indicating whether users-to-tenants is one-to-one or one-to-many.
type UserTenantRelationType int

const (
	// UserTenantRelationNone multi-tenancy disabled (e.g., single-tenant mode)
	UserTenantRelationNone UserTenantRelationType = iota

	// UserTenantRelationOneToOne users and tenants have a one-to-one relationship: each user belongs to exactly one tenant
	UserTenantRelationOneToOne

	// UserTenantRelationOneToMany users and tenants have a one-to-many relationship: each user may belong to multiple tenants
	UserTenantRelationOneToMany
)

const (
	// DefaultUserTenantRelationType default user-tenant relationship
	// If multi-tenancy is enabled, UserTenantRelationOneToOne is recommended; one-to-one by default.
	DefaultUserTenantRelationType UserTenantRelationType = UserTenantRelationOneToOne

	// IsTenantModeEnabled whether tenant mode is enabled
	IsTenantModeEnabled = DefaultUserTenantRelationType == UserTenantRelationOneToOne || DefaultUserTenantRelationType == UserTenantRelationOneToMany
)
