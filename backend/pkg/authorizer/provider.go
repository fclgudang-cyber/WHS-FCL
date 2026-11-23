package authorizer

import "context"

// PermissionData permission data
type PermissionData struct {
	Path   string
	Method string
	Domain string
}

type PermissionDataArray []PermissionData

// PermissionDataMap permission data map
type PermissionDataMap map[string]PermissionDataArray

// ModelDataMap model data map
type ModelDataMap map[string][]byte

// Provider permission data provider interface
type Provider interface {
	// ProvideModels provide model data
	ProvideModels(engineName string) ModelDataMap

	// ProvidePolicies provide policy data
	ProvidePolicies(ctx context.Context) (PermissionDataMap, error)
}
