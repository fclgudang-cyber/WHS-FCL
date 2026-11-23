package metadata

import (
	authenticationV1 "github.com/Mikdad-Force/Ghost/api/gen/go/authentication/service/v1"
	identityV1 "github.com/Mikdad-Force/Ghost/api/gen/go/identity/service/v1"
)

// NewSystemOperator creates OperatorMetadata for a system operator
func NewSystemOperator(tenantID uint64) *authenticationV1.OperatorMetadata {
	return &authenticationV1.OperatorMetadata{
		Type:      authenticationV1.OperatorMetadata_SYSTEM,
		UserId:    0, // a system operator's user ID is usually 0
		TenantId:  tenantID,
		DataScope: identityV1.DataScope_ALL, // system operators have full data permissions
	}
}

// NewServiceOperator creates OperatorMetadata for a service operator
func NewServiceOperator(userID, tenantID uint64) *authenticationV1.OperatorMetadata {
	return &authenticationV1.OperatorMetadata{
		Type:      authenticationV1.OperatorMetadata_SERVICE,
		UserId:    userID,
		TenantId:  tenantID,
		DataScope: identityV1.DataScope_ALL, // service operators have full data permissions
	}
}

// NewUserOperator creates OperatorMetadata for a user operator
func NewUserOperator(userID, tenantID, orgUnitID uint64, dataScope identityV1.DataScope) *authenticationV1.OperatorMetadata {
	return &authenticationV1.OperatorMetadata{
		Type:      authenticationV1.OperatorMetadata_USER,
		UserId:    userID,
		TenantId:  tenantID,
		OrgUnitId: orgUnitID,
		DataScope: dataScope,
	}
}
