package server

import (
	"context"

	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/middleware/logging"
	"github.com/go-kratos/kratos/v2/middleware/selector"
	"github.com/go-kratos/kratos/v2/transport/http"

	authzEngine "github.com/tx7do/kratos-authz/engine"
	authz "github.com/tx7do/kratos-authz/middleware"

	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"github.com/tx7do/kratos-bootstrap/rpc"

	swaggerUI "github.com/tx7do/kratos-swagger-ui"

	"github.com/Mikdad-Force/Ghost/app/app/service/cmd/server/assets"
	"github.com/Mikdad-Force/Ghost/app/app/service/internal/service"

	appV1 "github.com/Mikdad-Force/Ghost/api/gen/go/app/service/v1"
	auditV1 "github.com/Mikdad-Force/Ghost/api/gen/go/audit/service/v1"

	"github.com/Mikdad-Force/Ghost/pkg/middleware/auth"
	applogging "github.com/Mikdad-Force/Ghost/pkg/middleware/logging"
	entmiddleware "github.com/Mikdad-Force/Ghost/pkg/middleware/ent"
)

// NewRestMiddleware creates the middleware
func NewRestMiddleware(
	ctx *bootstrap.Context,
	accessTokenChecker auth.AccessTokenChecker,
	authorizer authzEngine.Engine,
	tenantResolver entmiddleware.TenantResolver,
) []middleware.Middleware {
	var ms []middleware.Middleware
	ms = append(ms, logging.Server(ctx.GetLogger()))

	// add white list for authentication.
	rpc.AddWhiteList(
		appV1.OperationAuthenticationServiceLogin,
	)

	ms = append(ms, applogging.Server(
		applogging.WithWriteApiLogFunc(func(ctx context.Context, data *auditV1.ApiAuditLog) error {
			return nil
		}),
		applogging.WithWriteLoginLogFunc(func(ctx context.Context, data *auditV1.LoginAuditLog) error {
			return nil
		}),
	))

	// Authentication must run before ent.Server(): auth.Server injects OperatorMetadata for non-whitelisted requests,
	// allowing ent.Server() to build a tenant-scoped UserViewer.
	// If the order is reversed, ent.Server() always falls back to SystemViewer with md==nil, breaking tenant isolation.
	ms = append(ms, selector.Server(
		auth.Server(
			auth.WithAccessTokenChecker(accessTokenChecker),
			auth.WithInjectMetadata(true),
			auth.WithInjectEnt(true),
		),
		authz.Server(authorizer),
	).Match(rpc.NewRestWhiteListMatcher()).Build())

	// ent.Server() must come after auth.Server: non-whitelisted requests already have OperatorMetadata injected
	// and can build a UserViewer; whitelisted (public) requests have md==nil, so the injected TenantResolver
	// resolves tenant_id by Host and injects a read-only AnonymousTenantViewer (tenant-isolated); on resolution
	// failure, fail-close by injecting noopContext (deny) instead of falling back to SystemViewer to avoid cross-tenant leaks.
	ms = append(ms, entmiddleware.Server(entmiddleware.WithTenantResolver(tenantResolver)))

	return ms
}

// NewRestServer new an REST server.
func NewRestServer(
	ctx *bootstrap.Context,

	middlewares []middleware.Middleware,

	authenticationService *service.AuthenticationService,
	fileTransferService *service.FileTransferService,
	userProfileService *service.UserProfileService,

	warehouseService *service.WarehouseService,
	locationService *service.LocationService,
	stockQuantService *service.StockQuantService,
	stockLotService *service.StockLotService,
	stockPickingService *service.StockPickingService,
	purchaseService *service.PurchaseService,

	approvalRequestService *service.ApprovalRequestService,

	dictEntryLookupService *service.DictEntryLookup,

	// register:rest-param ── append new module service parameters after this line (make register tool anchor, do not remove)
) *http.Server {
	cfg := ctx.GetConfig()

	if cfg == nil || cfg.Server == nil || cfg.Server.Rest == nil {
		return nil
	}

	srv, err := rpc.CreateRestServer(cfg, middlewares...)
	if err != nil {
		panic(err)
	}

	appV1.RegisterAuthenticationServiceHTTPServer(srv, authenticationService)
	appV1.RegisterFileTransferServiceHTTPServer(srv, fileTransferService)
	appV1.RegisterUserProfileServiceHTTPServer(srv, userProfileService)

	appV1.RegisterWarehouseServiceHTTPServer(srv, warehouseService)
	appV1.RegisterLocationServiceHTTPServer(srv, locationService)
	appV1.RegisterStockQuantServiceHTTPServer(srv, stockQuantService)
	appV1.RegisterStockLotServiceHTTPServer(srv, stockLotService)
	appV1.RegisterStockPickingServiceHTTPServer(srv, stockPickingService)
	appV1.RegisterPurchaseServiceHTTPServer(srv, purchaseService)

	appV1.RegisterApprovalRequestServiceHTTPServer(srv, approvalRequestService)

	appV1.RegisterDictEntryLookupHTTPServer(srv, dictEntryLookupService)



	// register:rest-route ── register new module service routes after this line (make register tool anchor, do not remove)

	if cfg.GetServer().GetRest().GetEnableSwagger() {
		swaggerUI.RegisterSwaggerUIServerWithOption(
			srv,
			swaggerUI.WithTitle("GhostWMS App API"),
			swaggerUI.WithMemoryData(assets.OpenApiData, "yaml"),
		)
	}

	return srv
}
