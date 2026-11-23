package main

import (
	"github.com/go-kratos/kratos/v2"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"github.com/Mikdad-Force/Ghost/app/app/service/internal/data"
	"github.com/Mikdad-Force/Ghost/app/app/service/internal/server"
	"github.com/Mikdad-Force/Ghost/app/app/service/internal/service"
	"github.com/Mikdad-Force/Ghost/pkg/middleware/auth"
)

// initApp assembles the whole application by hand, the dependency injection point of this service (replacing the original google/wire generation).
// initApp assembles the whole application by hand — the dependency injection point.
//
// The wiring is strictly layered; reading top-down follows the dependency direction:
// The wiring is strictly layered; reading top-down follows the dependency direction:
//
//	Infrastructure → service clients (data) → service layer (service) → transport layer (server)
//
// This service is a BFF gateway: it does not connect to a database directly; the repository layer is replaced by gRPC service clients to core-service.
// Conventions:
//   - To add a module: append a service-client line, then a service constructor, then pass it to NewRestServer; a missing connection is a compile error at the call site.
//     To add a module: append a service-client line, then a service constructor, then pass it to
//     NewRestServer; a missing connection is a compile error at the call site.
//   - Resources owning a cleanup register it immediately after creation; on any failure, rollback runs
//     registered cleanups in reverse order (shutdown and mid-way failure share the same LIFO path).
//     Resources owning a cleanup register it immediately; rollback runs them LIFO both on
//     mid-way failure and on shutdown.
//   - Construction and parameter passing only; no business logic in this file.
//     Construction and parameter passing only; no business logic in this file.
func initApp(ctx *bootstrap.Context) (*kratos.App, func(), error) {
	// Cleanup registry: this service has no cleanup-owning resources; rollback is a no-op to keep the return signature consistent across services.
	// No cleanup-owning resources in this service; rollback is a no-op kept for
	// signature parity across the wiring files.
	var cleanups []func()
	rollback := func() {
		for i := len(cleanups) - 1; i >= 0; i-- {
			cleanups[i]()
		}
	}

	// ═══════════════════════ 1. Infrastructure ═══════════════════════

	discovery := data.NewDiscovery(ctx)
	authenticationServiceClient := data.NewAuthenticationServiceClient(ctx, discovery)
	clientType := data.NewClientType()
	accessTokenChecker := auth.NewTokenChecker(ctx, authenticationServiceClient, clientType)
	engine := data.NewAuthorizer()
	tenantServiceClient := data.NewTenantServiceClient(ctx, discovery)
	tenantResolver := data.NewTenantResolver(tenantServiceClient)
	minIOClient := data.NewMinIoClient(ctx)

	// ═══════════════════════ 2. Service clients (internal/data) ═══════════════════════

	fileServiceClient := data.NewFileServiceClient(ctx, discovery)
	userServiceClient := data.NewUserServiceClient(ctx, discovery)
	orgUnitServiceClient := data.NewOrgUnitServiceClient(ctx, discovery)
	positionServiceClient := data.NewPositionServiceClient(ctx, discovery)
	roleServiceClient := data.NewRoleServiceClient(ctx, discovery)
	userCredentialServiceClient := data.NewUserCredentialServiceClient(ctx, discovery)
	warehouseServiceClient := data.NewWarehouseServiceClient(ctx, discovery)
	locationServiceClient := data.NewLocationServiceClient(ctx, discovery)
	stockQuantServiceClient := data.NewStockQuantServiceClient(ctx, discovery)
	stockLotServiceClient := data.NewStockLotServiceClient(ctx, discovery)
	stockPickingServiceClient := data.NewStockPickingServiceClient(ctx, discovery)
	purchaseServiceClient := data.NewPurchaseServiceClient(ctx, discovery)
	approvalRequestServiceClient := data.NewApprovalRequestServiceClient(ctx, discovery)
	dictEntryServiceClient := data.NewDictEntryServiceClient(ctx, discovery)

	// ── register:client ── register new module service clients after this line (make register tool anchor, do not remove)

	// ═══════════════════════ 3. Service layer (internal/service) ═══════════════════════

	authenticationService := service.NewAuthenticationService(ctx, authenticationServiceClient)
	fileTransferService := service.NewFileTransferService(ctx, minIOClient, fileServiceClient)
	userProfileService := service.NewUserProfileService(ctx, userServiceClient, tenantServiceClient, orgUnitServiceClient, positionServiceClient, roleServiceClient, userCredentialServiceClient)
	warehouseService := service.NewWarehouseService(ctx, warehouseServiceClient)
	locationService := service.NewLocationService(ctx, locationServiceClient)
	stockQuantService := service.NewStockQuantService(ctx, stockQuantServiceClient)
	stockLotService := service.NewStockLotService(ctx, stockLotServiceClient)
	stockPickingService := service.NewStockPickingService(ctx, stockPickingServiceClient)
	purchaseService := service.NewPurchaseService(ctx, purchaseServiceClient)
	approvalRequestService := service.NewApprovalRequestService(ctx, approvalRequestServiceClient)
	dictEntryLookup := service.NewDictEntryLookup(ctx, dictEntryServiceClient)

	// ── register:service ── register new module services after this line (make register tool anchor, do not remove)

	// ═══════════════════════ 4. Transport layer (internal/server) ═══════════════════════

	restMiddlewares := server.NewRestMiddleware(ctx, accessTokenChecker, engine, tenantResolver)

	httpServer := server.NewRestServer(ctx, restMiddlewares,
		authenticationService,
		fileTransferService,
		userProfileService,
		warehouseService,
		locationService,
		stockQuantService,
		stockLotService,
		stockPickingService,
		purchaseService,
		approvalRequestService,
		dictEntryLookup,
		// register:rest-arg ── append new module service arguments after this line (make register tool anchor, do not remove)
	)

	grpcMiddlewares := server.NewGrpcMiddleware(ctx)

	grpcServer, err := server.NewGrpcServer(ctx, grpcMiddlewares)
	if err != nil {
		rollback()
		return nil, nil, err
	}

	sseServer := server.NewSseServer(ctx, authenticationServiceClient)

	return newApp(ctx, httpServer, grpcServer, sseServer), rollback, nil
}
