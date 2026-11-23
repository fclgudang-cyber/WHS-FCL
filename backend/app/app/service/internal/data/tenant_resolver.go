package data

import (
	"context"

	identityV1 "github.com/Mikdad-Force/Ghost/api/gen/go/identity/service/v1"
	entmiddleware "github.com/Mikdad-Force/Ghost/pkg/middleware/ent"
)

// tenantResolver adapts the core TenantServiceClient to the ent middleware's TenantResolver.
//
// Used by the app BFF to resolve tenant_id by Host for anonymous (whitelisted) requests. Only forwards
// ResolveTenantByDomain; does not expose other tenant query surfaces.
type tenantResolver struct {
	client identityV1.TenantServiceClient
}

// NewTenantResolver constructs the tenant resolver injected into the ent middleware.
func NewTenantResolver(client identityV1.TenantServiceClient) entmiddleware.TenantResolver {
	if client == nil {
		return nil
	}
	return tenantResolver{client: client}
}

func (r tenantResolver) ResolveTenantIDByDomain(ctx context.Context, domain string) (uint32, error) {
	resp, err := r.client.ResolveTenantByDomain(ctx, &identityV1.ResolveTenantByDomainRequest{Domain: domain})
	if err != nil {
		return 0, err
	}
	if resp == nil {
		return 0, nil
	}
	return resp.GetTenantId(), nil
}
