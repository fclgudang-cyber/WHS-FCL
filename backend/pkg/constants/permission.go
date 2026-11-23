package constants

const (
	// SystemPermissionCodePrefix system permission code prefix
	SystemPermissionCodePrefix = "sys:"

	// SystemAccessBackendPermissionCode permission code for accessing the admin backend
	SystemAccessBackendPermissionCode = SystemPermissionCodePrefix + "access_backend"

	// SystemManageTenantsPermissionCode permission code for managing tenants
	SystemManageTenantsPermissionCode = SystemPermissionCodePrefix + "manage_tenants"

	// SystemAuditLogsPermissionCode permission code for audit logs
	SystemAuditLogsPermissionCode = SystemPermissionCodePrefix + "audit_logs"

	// SystemPlatformAdminPermissionCode platform administrator permission code
	SystemPlatformAdminPermissionCode = SystemPermissionCodePrefix + "platform_admin"
	// SystemTenantManagerPermissionCode tenant administrator permission code
	SystemTenantManagerPermissionCode = SystemPermissionCodePrefix + "tenant_manager"

	// SystemPermissionModule system permission module identifier
	SystemPermissionModule = "sys"

	// DefaultBizPermissionModule business permission module identifier
	DefaultBizPermissionModule = "biz"

	// UncategorizedPermissionGroup uncategorized permission group identifier
	UncategorizedPermissionGroup = "uncategorized"
)

// ProtectedPermissionCodes protected permission codes (must not be deleted)
var ProtectedPermissionCodes = []string{
	SystemAccessBackendPermissionCode,
	SystemManageTenantsPermissionCode,
	SystemAuditLogsPermissionCode,
	SystemPlatformAdminPermissionCode,
	SystemTenantManagerPermissionCode,
}
