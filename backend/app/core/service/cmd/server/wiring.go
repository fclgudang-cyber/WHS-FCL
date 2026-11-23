package main

import (
	"github.com/go-kratos/kratos/v2"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/client"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/server"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/service"
)

// initApp assembles the whole application by hand — the dependency injection point
// (replaces the original google/wire generation).
//
// The wiring is strictly layered; reading top-down follows the dependency direction:
//
//	Infrastructure → repository layer (data) → service layer (service) → transport layer (server)
//
// Conventions:
//   - To add a repo/service: append one constructor line in its layer section, then pass it to
//     downstream consumers; a missing connection is a compile error at the call site.
//   - Resources owning a cleanup register it immediately; rollback runs them LIFO both on
//     mid-way failure and on shutdown.
//   - Construction and parameter passing only; no business logic in this file.
func initApp(ctx *bootstrap.Context) (*kratos.App, func(), error) {
	// Cleanup registry; rollback runs entries in reverse order.
	var cleanups []func()
	rollback := func() {
		for i := len(cleanups) - 1; i >= 0; i-- {
			cleanups[i]()
		}
	}

	// ═══════════════════════ 1. Infrastructure ═══════════════════════

	authenticatorOption := data.NewAuthenticatorConfig(ctx)
	redisClient, cleanupRedis, err := client.NewRedisClient(ctx)
	if err != nil {
		rollback()
		return nil, nil, err
	}
	cleanups = append(cleanups, cleanupRedis)

	userTokenCache := data.NewUserTokenCache(ctx, redisClient)
	authenticator := data.NewAuthenticator(ctx, authenticatorOption, userTokenCache)
	entClient, cleanupEnt, err := client.NewEntClient(ctx)
	if err != nil {
		rollback()
		return nil, nil, err
	}
	cleanups = append(cleanups, cleanupEnt)

	crypto := data.NewPasswordCrypto()
	minIOClient := client.NewMinIoClient(ctx)
	contactCodeCache := data.NewContactCodeCache(ctx, redisClient)

	// ═══════════════════════ 2. Repository layer (internal/data) ═══════════════════════

	userCredentialRepo := data.NewUserCredentialRepo(ctx, entClient, crypto)
	userRoleRepo := data.NewUserRoleRepo(ctx, entClient)
	userOrgUnitRepo := data.NewUserOrgUnitRepo(ctx, entClient)
	userPositionRepo := data.NewUserPositionRepo(ctx, entClient)
	membershipRoleRepo := data.NewMembershipRoleRepo(ctx, entClient)
	membershipPositionRepo := data.NewMembershipPositionRepo(ctx, entClient)
	membershipOrgUnitRepo := data.NewMembershipOrgUnitRepo(ctx, entClient)
	membershipRepo := data.NewMembershipRepo(ctx, entClient, membershipRoleRepo, membershipPositionRepo, membershipOrgUnitRepo)
	userRepo := data.NewUserRepo(ctx, entClient, userRoleRepo, userOrgUnitRepo, userPositionRepo, membershipRepo)
	rolePermissionRepo := data.NewRolePermissionRepo(ctx, entClient)
	permissionApiRepo := data.NewPermissionApiRepo(ctx, entClient)
	permissionMenuRepo := data.NewPermissionMenuRepo(ctx, entClient)
	permissionRepo := data.NewPermissionRepo(ctx, entClient, permissionApiRepo, permissionMenuRepo, rolePermissionRepo)
	roleMetadataRepo := data.NewRoleMetadataRepo(ctx, entClient)
	roleRepo := data.NewRoleRepo(ctx, entClient, rolePermissionRepo, permissionRepo, roleMetadataRepo, userRoleRepo)
	tenantRepo := data.NewTenantRepo(ctx, entClient)
	loginPolicyRepo := data.NewLoginPolicyRepo(ctx, entClient)
	taskRepo := data.NewTaskRepo(ctx, entClient)
	warehouseRepo := data.NewWarehouseRepo(ctx, entClient)
	locationRepo := data.NewLocationRepo(ctx, entClient)
	stockQuantRepo := data.NewStockQuantRepo(ctx, entClient)
	stockMoveLineRepo := data.NewStockMoveLineRepo(ctx, entClient)
	stockLotRepo := data.NewStockLotRepo(ctx, entClient)
	stockMoveRepo := data.NewStockMoveRepo(ctx, entClient)
	stockPickingRepo := data.NewStockPickingRepo(ctx, entClient, stockMoveRepo)
	purchaseRepo := data.NewPurchaseRepo(ctx, entClient)
	waveRepo := data.NewWaveRepo(ctx, entClient)
	pickingTaskRepo := data.NewPickingTaskRepo(ctx, entClient)
	pickingCartRepo := data.NewPickingCartRepo(ctx, entClient)
	settingRepo := data.NewSettingRepo(ctx, entClient)
	sortSessionRepo := data.NewSortSessionRepo(ctx, entClient)
	orderRepo := data.NewOrderRepo(ctx, entClient)
	approvalRequestRepo := data.NewApprovalRequestRepo(ctx, entClient)
	internalMessageRecipientRepo := data.NewInternalMessageRecipientRepo(ctx, entClient)
	internalMessageRepo := data.NewInternalMessageRepo(ctx, entClient, internalMessageRecipientRepo)
	approvalFlowRepo := data.NewApprovalFlowRepo(ctx, entClient)
	productRepo := data.NewProductRepo(ctx, entClient)
	fileRepo := data.NewFileRepo(ctx, entClient)
	dictEntryI18nRepo := data.NewDictEntryI18nRepo(ctx, entClient)
	dictEntryRepo := data.NewDictEntryRepo(ctx, entClient, dictEntryI18nRepo)
	dictTypeRepo := data.NewDictTypeRepo(ctx, entClient, dictEntryRepo)
	languageRepo := data.NewLanguageRepo(ctx, entClient)
	positionRepo := data.NewPositionRepo(ctx, entClient)
	orgUnitRepo := data.NewOrgUnitRepo(ctx, entClient)
	menuRepo := data.NewMenuRepo(ctx, entClient)
	apiRepo := data.NewApiRepo(ctx, entClient)
	permissionGroupRepo := data.NewPermissionGroupRepo(ctx, entClient)
	permissionAuditLogRepo := data.NewPermissionAuditLogRepo(ctx, entClient)
	policyEvaluationLogRepo := data.NewPolicyEvaluationLogRepo(ctx, entClient)
	loginAuditLogRepo := data.NewLoginAuditLogRepo(ctx, entClient)
	apiAuditLogRepo := data.NewApiAuditLogRepo(ctx, entClient)
	operationAuditLogRepo := data.NewOperationAuditLogRepo(ctx, entClient)
	dataAccessAuditLogRepo := data.NewDataAccessAuditLogRepo(ctx, entClient)
	internalMessageCategoryRepo := data.NewInternalMessageCategoryRepo(ctx, entClient)

	// ── register:repo ── register new module repositories after this line (make register tool anchor, do not remove)

	// ═══════════════════════ 3. Service layer (internal/service) ═══════════════════════

	authenticationService := service.NewAuthenticationService(ctx, authenticator, userCredentialRepo, userRepo, roleRepo, tenantRepo, permissionRepo)
	loginPolicyService := service.NewLoginPolicyService(ctx, loginPolicyRepo)
	userCredentialService := service.NewUserCredentialService(ctx, userCredentialRepo)
	taskService := service.NewTaskService(ctx, taskRepo, userRepo)
	warehouseService := service.NewWarehouseService(ctx, warehouseRepo, locationRepo)
	locationService := service.NewLocationService(ctx, locationRepo)
	stockQuantService := service.NewStockQuantService(ctx, stockQuantRepo, stockMoveLineRepo, warehouseRepo)
	stockLotService := service.NewStockLotService(ctx, stockLotRepo)
	stockPickingService := service.NewStockPickingService(ctx, stockPickingRepo, stockQuantRepo, stockMoveLineRepo, stockLotRepo, locationRepo, purchaseRepo)
	purchaseService := service.NewPurchaseService(ctx, purchaseRepo, locationRepo, stockPickingRepo)
	pickingTaskService := service.NewPickingTaskService(ctx, pickingTaskRepo, pickingCartRepo, stockPickingRepo, waveRepo)
	waveService := service.NewWaveService(ctx, waveRepo, stockQuantRepo, pickingTaskRepo, pickingCartRepo)
	settingService := service.NewSettingService(ctx, settingRepo)
	sortingService := service.NewSortingService(ctx, sortSessionRepo)
	orderService := service.NewOrderService(ctx, orderRepo, stockPickingRepo, stockPickingService)
	approvalRequestService := service.NewApprovalRequestService(ctx, approvalRequestRepo, approvalFlowRepo, internalMessageRepo, internalMessageRecipientRepo)
	approvalFlowService := service.NewApprovalFlowService(ctx, approvalFlowRepo)
	productService := service.NewProductService(ctx, productRepo)
	fileService := service.NewFileService(ctx, fileRepo, minIOClient)
	dictTypeService := service.NewDictTypeService(ctx, dictTypeRepo)
	dictEntryService := service.NewDictEntryService(ctx, dictEntryRepo)
	languageService := service.NewLanguageService(ctx, languageRepo)
	tenantService := service.NewTenantService(ctx, tenantRepo, userRepo, userCredentialRepo, roleRepo, locationRepo, warehouseService, productService)
	loggingContactSender := service.NewLoggingContactSender(ctx)
	userService := service.NewUserService(ctx, userRepo, roleRepo, userCredentialRepo, positionRepo, orgUnitRepo, tenantRepo, membershipRepo, minIOClient, fileRepo, contactCodeCache, loggingContactSender)
	roleService := service.NewRoleService(ctx, roleRepo, tenantRepo, userRoleRepo, userRepo)
	positionService := service.NewPositionService(ctx, positionRepo, orgUnitRepo)
	orgUnitService := service.NewOrgUnitService(ctx, orgUnitRepo, userRepo)
	menuService := service.NewMenuService(ctx, menuRepo)
	apiService := service.NewApiService(ctx, apiRepo)
	permissionService := service.NewPermissionService(ctx, permissionRepo, permissionGroupRepo, menuRepo, apiRepo, roleRepo)
	permissionGroupService := service.NewPermissionGroupService(ctx, permissionGroupRepo, permissionRepo)
	permissionAuditLogService := service.NewPermissionAuditLogService(ctx, permissionAuditLogRepo)
	policyEvaluationLogService := service.NewPolicyEvaluationLogService(ctx, policyEvaluationLogRepo)
	loginAuditLogService := service.NewLoginAuditLogService(ctx, loginAuditLogRepo)
	apiAuditLogService := service.NewApiAuditLogService(ctx, apiAuditLogRepo, apiRepo)
	operationAuditLogService := service.NewOperationAuditLogService(ctx, operationAuditLogRepo)
	dataAccessAuditLogService := service.NewDataAccessAuditLogService(ctx, dataAccessAuditLogRepo)
	internalMessageService := service.NewInternalMessageService(ctx, internalMessageRepo, internalMessageCategoryRepo, internalMessageRecipientRepo, userRepo)
	internalMessageCategoryService := service.NewInternalMessageCategoryService(ctx, internalMessageCategoryRepo)
	internalMessageRecipientService := service.NewInternalMessageRecipientService(ctx, internalMessageRepo, internalMessageRecipientRepo)
	demoDataService := service.NewDemoDataService(ctx, tenantService, warehouseService, productService, stockQuantRepo, locationRepo)

	// ── register:service ── register new module services after this line (make register tool anchor, do not remove)

	// ═══════════════════════ 4. Transport layer (internal/server) ═══════════════════════

	grpcMiddlewares := server.NewGrpcMiddleware(ctx)

	grpcServer, err := server.NewGrpcServer(ctx, grpcMiddlewares,
		authenticationService,
		loginPolicyService,
		userCredentialService,
		taskService,
		warehouseService,
		locationService,
		stockQuantService,
		stockLotService,
		stockPickingService,
		purchaseService,
		waveService,
		pickingTaskService,
		orderService,
		settingService,
		sortingService,
		approvalRequestService,
		approvalFlowService,
		productService,
		fileService,
		dictTypeService,
		dictEntryService,
		languageService,
		tenantService,
		userService,
		roleService,
		positionService,
		orgUnitService,
		menuService,
		apiService,
		permissionService,
		permissionGroupService,
		permissionAuditLogService,
		policyEvaluationLogService,
		loginAuditLogService,
		apiAuditLogService,
		operationAuditLogService,
		dataAccessAuditLogService,
		internalMessageService,
		internalMessageCategoryService,
		internalMessageRecipientService,
		demoDataService,
		// register:grpc-arg ── append new module service arguments after this line (make register tool anchor, do not remove)
	)
	if err != nil {
		rollback()
		return nil, nil, err
	}

	asynqServer := server.NewAsynqServer(ctx, taskService)

	return newApp(ctx, grpcServer, asynqServer), rollback, nil
}
