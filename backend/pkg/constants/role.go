package constants

const (
	// RoleCodeSpilt role code separator
	RoleCodeSpilt = ":"

	// TemplateRoleCodePrefix template role code prefix
	TemplateRoleCodePrefix = "template" + RoleCodeSpilt
	// PlatformRoleCodePrefix platform role code prefix
	PlatformRoleCodePrefix = "platform" + RoleCodeSpilt
	// TenantRoleCodePrefix tenant role code prefix
	TenantRoleCodePrefix = "tenant" + RoleCodeSpilt

	// PlatformAdminRoleCode platform administrator role code
	PlatformAdminRoleCode = PlatformRoleCodePrefix + "admin"
	// TenantAdminRoleCode tenant administrator role code
	TenantAdminRoleCode = TenantRoleCodePrefix + "manager"
	// TenantAdminTemplateRoleCode tenant administrator template role code
	TenantAdminTemplateRoleCode = TemplateRoleCodePrefix + TenantAdminRoleCode

	// DefaultPlatformAdminRoleName default name of the platform administrator role
	DefaultPlatformAdminRoleName = "Platform Administrator"
	// DefaultTenantManagerRoleName default name of the tenant administrator role
	DefaultTenantManagerRoleName = "Tenant Administrator"
)

func HasRoleCodePrefix(roleCode string, prefix string) bool {
	return len(roleCode) >= len(prefix) && roleCode[0:len(prefix)] == prefix
}

func IsPlatformRoleCode(roleCode string) bool {
	return HasRoleCodePrefix(roleCode, PlatformRoleCodePrefix)
}

func IsTenantRoleCode(roleCode string) bool {
	return HasRoleCodePrefix(roleCode, TenantRoleCodePrefix)
}

func IsTemplateRoleCode(roleCode string) bool {
	return HasRoleCodePrefix(roleCode, TemplateRoleCodePrefix)
}

func ExtractRoleCodeFromTemplate(roleCode string) string {
	if IsTemplateRoleCode(roleCode) {
		return roleCode[len(TemplateRoleCodePrefix):]
	}
	return roleCode
}

// Chart of accounts codes (simple general ledger, fixed values for fin_accounts.code)
const (
	AccountCodeCash        = "1001" // Petty cash
	AccountCodeBank        = "1002" // Bank deposits
	AccountCodeAR          = "1122" // Accounts receivable
	AccountCodeInventory   = "1405" // Inventory (merchandise)
	AccountCodePendingLoss = "1901" // Pending property gains/losses (inventory count adjustments)
	AccountCodeAP          = "2202" // Accounts payable
	AccountCodeRevenue     = "6001" // Revenue from main operations
	AccountCodeCOGS        = "6401" // Cost of main operations
)
