package main

import (
	"github.com/Mikdad-Force/Ghost/app/admin/service/internal/data"
	"github.com/Mikdad-Force/Ghost/app/admin/service/internal"
	"github.com/Mikdad-Force/Ghost/app/admin/service/internal/server"
	"github.com/Mikdad-Force/Ghost/app/admin/service/internal/service"
	"github.com/Mikdad-Force/Ghost/pkg/middleware/auth"
	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
)

// initApp assembles the whole application by hand; it is this service's dependency injection point (replacing the original google/wire generation).
// initApp assembles the whole application by hand — the dependency injection point.
//
// The wiring is strictly layered in one direction; reading top-down follows the dependency direction:
// The wiring is strictly layered; reading top-down follows the dependency direction:
//
//	Infrastructure → service clients (data) → service layer (service) → transport layer (server)
//
// This service is a BFF gateway: it does not connect to the database directly; the repository layer is replaced by gRPC service clients to core-service.
// Conventions:
//   - To add a module: first append a service-client line, then a service constructor line, and pass it to NewRestServer; a missing connection is a compile error at the call site.
//     To add a module: append a service-client line, then a service constructor, then pass it to
//     NewRestServer; a missing connection is a compile error at the call site.
//   - Resources owning a cleanup register it into cleanups immediately after successful creation; if any step fails, rollback runs the registered
//     cleanups in reverse order (shutdown and mid-way failure share the same LIFO path).
//     Resources owning a cleanup register it immediately; rollback runs them LIFO both on
//     mid-way failure and on shutdown.
//   - This file only does construction and parameter passing; no business logic.
//     Construction and parameter passing only; no business logic in this file.
func initApp(ctx *bootstrap.Context) (*kratos.App, func(), error) {
	// Cleanup registry; rollback runs entries in reverse order.
	// Cleanup registry; rollback runs entries in reverse order.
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
	redisClient, cleanupRedis, err := data.NewRedisClient(ctx)
	if err != nil {
		rollback()
		return nil, nil, err
	}
	cleanups = append(cleanups, cleanupRedis)

	// Backend FCL berjalan di dalam admin-service (tanpa service terpisah).
	// Kegagalan koneksi DB FCL tidak boleh menghentikan service utama.
	if fclServers, ferr := fcl.Start(); ferr != nil {
		log.Errorf("fcl backend disabled: %v", ferr)
	} else {
		cleanups = append(cleanups, func() { fcl.Stop(fclServers) })
	}

	captcha := data.NewCaptcha(redisClient)
	minIOClient := data.NewMinIoClient(ctx)

	// ═══════════════════════ 2. Service clients (internal/data) ═══════════════════════

	apiAuditLogServiceClient := data.NewApiAuditLogServiceClient(ctx, discovery)
	loginAuditLogServiceClient := data.NewLoginAuditLogServiceClient(ctx, discovery)
	userServiceClient := data.NewUserServiceClient(ctx, discovery)
	tenantServiceClient := data.NewTenantServiceClient(ctx, discovery)
	orgUnitServiceClient := data.NewOrgUnitServiceClient(ctx, discovery)
	positionServiceClient := data.NewPositionServiceClient(ctx, discovery)
	roleServiceClient := data.NewRoleServiceClient(ctx, discovery)
	userCredentialServiceClient := data.NewUserCredentialServiceClient(ctx, discovery)
	menuServiceClient := data.NewMenuServiceClient(ctx, discovery)
	apiServiceClient := data.NewApiServiceClient(ctx, discovery)
	permissionServiceClient := data.NewPermissionServiceClient(ctx, discovery)
	permissionGroupServiceClient := data.NewPermissionGroupServiceClient(ctx, discovery)
	taskServiceClient := data.NewTaskServiceClient(ctx, discovery)
	warehouseServiceClient := data.NewWarehouseServiceClient(ctx, discovery)
	locationServiceClient := data.NewLocationServiceClient(ctx, discovery)
	stockQuantServiceClient := data.NewStockQuantServiceClient(ctx, discovery)
	stockLotServiceClient := data.NewStockLotServiceClient(ctx, discovery)
	stockPickingServiceClient := data.NewStockPickingServiceClient(ctx, discovery)
	purchaseServiceClient := data.NewPurchaseServiceClient(ctx, discovery)
	orderServiceClient := data.NewOrderServiceClient(ctx, discovery)
	pickingTaskServiceClient := data.NewPickingTaskServiceClient(ctx, discovery)
	waveServiceClient := data.NewWaveServiceClient(ctx, discovery)
	settingServiceClient := data.NewSettingServiceClient(ctx, discovery)
	sortingServiceClient := data.NewSortingServiceClient(ctx, discovery)
	approvalRequestServiceClient := data.NewApprovalRequestServiceClient(ctx, discovery)
	approvalFlowServiceClient := data.NewApprovalFlowServiceClient(ctx, discovery)
	productServiceClient := data.NewProductServiceClient(ctx, discovery)
	loginPolicyServiceClient := data.NewLoginPolicyServiceClient(ctx, discovery)
	dictTypeServiceClient := data.NewDictTypeServiceClient(ctx, discovery)
	dictEntryServiceClient := data.NewDictEntryServiceClient(ctx, discovery)
	languageServiceClient := data.NewLanguageServiceClient(ctx, discovery)
	fileServiceClient := data.NewFileServiceClient(ctx, discovery)
	internalMessageServiceClient := data.NewInternalMessageServiceClient(ctx, discovery)
	internalMessageCategoryServiceClient := data.NewInternalMessageCategoryServiceClient(ctx, discovery)
	internalMessageRecipientServiceClient := data.NewInternalMessageRecipientServiceClient(ctx, discovery)
	dataAccessAuditLogServiceClient := data.NewDataAccessAuditLogServiceClient(ctx, discovery)
	policyEvaluationLogServiceClient := data.NewPolicyEvaluationLogServiceClient(ctx, discovery)
	operationAuditLogServiceClient := data.NewOperationAuditLogServiceClient(ctx, discovery)
	permissionAuditLogServiceClient := data.NewPermissionAuditLogServiceClient(ctx, discovery)

	// ── register:client ── register new module service clients after this line (make register tool anchor, do not delete)

	// ═══════════════════════ 3. Service layer (internal/service) ═══════════════════════

	userService := service.NewUserService(ctx, userServiceClient, tenantServiceClient, orgUnitServiceClient, positionServiceClient, roleServiceClient, userCredentialServiceClient)
	userProfileService := service.NewUserProfileService(ctx, userServiceClient, tenantServiceClient, orgUnitServiceClient, positionServiceClient, roleServiceClient, userCredentialServiceClient)
	roleService := service.NewRoleService(ctx, roleServiceClient, tenantServiceClient)
	tenantService := service.NewTenantService(ctx, userServiceClient, userCredentialServiceClient, tenantServiceClient, roleServiceClient, captcha)
	orgUnitService := service.NewOrgUnitService(ctx, orgUnitServiceClient, userServiceClient)
	positionService := service.NewPositionService(ctx, positionServiceClient, orgUnitServiceClient)
	menuService := service.NewMenuService(ctx, menuServiceClient)
	apiService := service.NewApiService(ctx, apiServiceClient)
	permissionGroupService := service.NewPermissionGroupService(ctx, permissionServiceClient, permissionGroupServiceClient)
	permissionService := service.NewPermissionService(ctx, permissionServiceClient, permissionGroupServiceClient, roleServiceClient, apiServiceClient, menuServiceClient)
	adminPortalService := service.NewRouterService(ctx, menuServiceClient, permissionServiceClient, roleServiceClient, userServiceClient)
	taskService := service.NewTaskService(ctx, taskServiceClient)
	warehouseService := service.NewWarehouseService(ctx, warehouseServiceClient)
	locationService := service.NewLocationService(ctx, locationServiceClient)
	stockQuantService := service.NewStockQuantService(ctx, stockQuantServiceClient)
	stockLotService := service.NewStockLotService(ctx, stockLotServiceClient)
	stockPickingService := service.NewStockPickingService(ctx, stockPickingServiceClient)
	purchaseService := service.NewPurchaseService(ctx, purchaseServiceClient)
	orderService := service.NewOrderService(ctx, orderServiceClient)
	pickingTaskService := service.NewPickingTaskService(ctx, pickingTaskServiceClient)
	waveService := service.NewWaveService(ctx, waveServiceClient)
	settingService := service.NewSettingService(ctx, settingServiceClient)
	sortingService := service.NewSortingService(ctx, sortingServiceClient)
	approvalRequestService := service.NewApprovalRequestService(ctx, approvalRequestServiceClient)
	approvalFlowService := service.NewApprovalFlowService(ctx, approvalFlowServiceClient)
	productService := service.NewProductService(ctx, productServiceClient)
	authenticationService := service.NewAuthenticationService(ctx, authenticationServiceClient, captcha)
	loginPolicyService := service.NewLoginPolicyService(ctx, loginPolicyServiceClient)
	dictTypeService := service.NewDictTypeService(ctx, dictTypeServiceClient)
	dictEntryService := service.NewDictEntryService(ctx, dictEntryServiceClient)
	languageService := service.NewLanguageService(ctx, languageServiceClient)
	fileService := service.NewFileService(ctx, fileServiceClient)
	fileTransferService := service.NewFileTransferService(ctx, minIOClient, fileServiceClient)
	internalMessageService := service.NewInternalMessageService(ctx, internalMessageServiceClient, internalMessageCategoryServiceClient, internalMessageRecipientServiceClient, authenticationServiceClient, userServiceClient, clientType)
	internalMessageCategoryService := service.NewInternalMessageCategoryService(ctx, internalMessageCategoryServiceClient)
	internalMessageRecipientService := service.NewInternalMessageRecipientService(ctx, internalMessageServiceClient, internalMessageRecipientServiceClient)
	apiAuditLogService := service.NewApiAuditLogService(ctx, apiAuditLogServiceClient, apiServiceClient)
	dataAccessAuditLogService := service.NewDataAccessAuditLogService(ctx, dataAccessAuditLogServiceClient)
	loginAuditLogService := service.NewLoginAuditLogService(ctx, loginAuditLogServiceClient)
	policyEvaluationLogService := service.NewPolicyEvaluationLogService(ctx, policyEvaluationLogServiceClient)
	operationAuditLogService := service.NewOperationAuditLogService(ctx, operationAuditLogServiceClient)
	permissionAuditLogService := service.NewPermissionAuditLogService(ctx, permissionAuditLogServiceClient)

	// ── register:service ── register new module services after this line (make register tool anchor, do not delete)

	// ═══════════════════════ 4. Transport layer (internal/server) ═══════════════════════

	restMiddlewares := server.NewRestMiddleware(ctx, accessTokenChecker, engine, apiAuditLogServiceClient, loginAuditLogServiceClient)

	httpServer := server.NewRestServer(ctx, restMiddlewares,
		userService,
		userProfileService,
		roleService,
		tenantService,
		orgUnitService,
		positionService,
		menuService,
		apiService,
		permissionGroupService,
		permissionService,
		adminPortalService,
		taskService,
		warehouseService,
		locationService,
		stockQuantService,
		stockLotService,
		stockPickingService,
		purchaseService,
		waveService,
		pickingTaskService,
		settingService,
		sortingService,
		orderService,
		approvalRequestService,
		approvalFlowService,
		productService,
		authenticationService,
		loginPolicyService,
		dictTypeService,
		dictEntryService,
		languageService,
		fileService,
		fileTransferService,
		internalMessageService,
		internalMessageCategoryService,
		internalMessageRecipientService,
		apiAuditLogService,
		dataAccessAuditLogService,
		loginAuditLogService,
		policyEvaluationLogService,
		operationAuditLogService,
		permissionAuditLogService,
		// register:rest-arg ── append new module service arguments after this line (make register tool anchor, do not delete)
	)

	grpcMiddlewares := server.NewGrpcMiddleware(ctx)

	grpcServer, err := server.NewGrpcServer(ctx, grpcMiddlewares)
	if err != nil {
		rollback()
		return nil, nil, err
	}

	sseServer := server.NewSseServer(ctx, internalMessageService)

	return newApp(ctx, httpServer, grpcServer, sseServer), rollback, nil
}
