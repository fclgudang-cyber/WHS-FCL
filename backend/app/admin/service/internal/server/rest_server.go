package server

import (
	"context"

	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/middleware/logging"
	"github.com/go-kratos/kratos/v2/middleware/selector"
	"github.com/go-kratos/kratos/v2/transport/http"

	authzEngine "github.com/tx7do/kratos-authz/engine"
	authz "github.com/tx7do/kratos-authz/middleware"

	swaggerUI "github.com/tx7do/kratos-swagger-ui"

	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"github.com/tx7do/kratos-bootstrap/rpc"

	"github.com/Mikdad-Force/Ghost/app/admin/service/cmd/server/assets"
	"github.com/Mikdad-Force/Ghost/app/admin/service/internal/service"

	adminV1 "github.com/Mikdad-Force/Ghost/api/gen/go/admin/service/v1"
	auditV1 "github.com/Mikdad-Force/Ghost/api/gen/go/audit/service/v1"
	identityV1 "github.com/Mikdad-Force/Ghost/api/gen/go/identity/service/v1"

	"github.com/Mikdad-Force/Ghost/pkg/metadata"
	"github.com/Mikdad-Force/Ghost/pkg/middleware/auth"
	applogging "github.com/Mikdad-Force/Ghost/pkg/middleware/logging"
	entmiddleware "github.com/Mikdad-Force/Ghost/pkg/middleware/ent"
)

// NewRestMiddleware creates middlewares
func NewRestMiddleware(
	ctx *bootstrap.Context,
	accessTokenChecker auth.AccessTokenChecker,
	authorizer authzEngine.Engine,
	apiAuditLogServiceClient auditV1.ApiAuditLogServiceClient,
	loginAuditLogServiceClient auditV1.LoginAuditLogServiceClient,
) []middleware.Middleware {
	var ms []middleware.Middleware
	ms = append(ms, logging.Server(ctx.GetLogger()))

	// add white list for authentication.
	// GenerateCaptcha and VerifyCaptcha must be in the whitelist, because login requires a captcha,
	// and the user has no token yet when fetching the captcha (chicken-and-egg problem).
	// SelfRegisterTenant is tenant self-registration (public endpoint, with built-in captcha verification to prevent abuse).
	rpc.AddWhiteList(
		adminV1.OperationAuthenticationServiceLogin,
		adminV1.OperationAuthenticationServiceGenerateCaptcha,
		adminV1.OperationAuthenticationServiceVerifyCaptcha,
		adminV1.OperationTenantServiceSelfRegisterTenant,
	)

	ms = append(ms, applogging.Server(
		applogging.WithWriteApiLogFunc(func(ctx context.Context, data *auditV1.ApiAuditLog) error {
			ctx, _ = metadata.NewContext(ctx, metadata.NewUserOperator(0, 0, 0, identityV1.DataScope_ALL))
			// TODO If the system load is low, writes can go to the database synchronously; otherwise an asynchronous approach is recommended, i.e., pushing to a queue.
			_, err := apiAuditLogServiceClient.Create(ctx, &auditV1.CreateApiAuditLogRequest{Data: data})
			return err
		}),
		applogging.WithWriteLoginLogFunc(func(ctx context.Context, data *auditV1.LoginAuditLog) error {
			// TODO If the system load is low, writes can go to the database synchronously; otherwise an asynchronous approach is recommended, i.e., pushing to a queue.
			ctx, _ = metadata.NewContext(ctx, metadata.NewUserOperator(0, 0, 0, identityV1.DataScope_ALL))
			_, err := loginAuditLogServiceClient.Create(ctx, &auditV1.CreateLoginAuditLogRequest{Data: data})
			return err
		}),
	))

	// Authorization must run before ent.Server(): auth.Server injects
	// OperatorMetadata for non-whitelisted requests, so ent.Server() can then build a tenant-scoped UserViewer from it.
	// If the order is reversed, ent.Server() always falls back to SystemViewer because md==nil, breaking tenant isolation.
	ms = append(ms, selector.Server(
		auth.Server(
			auth.WithAccessTokenChecker(accessTokenChecker),
			auth.WithInjectMetadata(true),
			auth.WithInjectEnt(true),
		),
		authz.Server(authorizer),
	).Match(rpc.NewRestWhiteListMatcher()).Build())

	// ent.Server() must run after auth.Server: by then non-whitelisted requests have OperatorMetadata injected
	// and can build a UserViewer; whitelisted requests (login/captcha) have md==nil but are whitelisted, falling back to SystemViewer.
	ms = append(ms, entmiddleware.Server())

	return ms
}

// NewRestServer new an REST server.
func NewRestServer(
	ctx *bootstrap.Context,

	middlewares []middleware.Middleware,

	userService *service.UserService,
	userProfileService *service.UserProfileService,
	roleService *service.RoleService,
	tenantService *service.TenantService,
	orgUnitService *service.OrgUnitService,
	positionService *service.PositionService,

	menuSvc *service.MenuService,
	apiService *service.ApiService,
	permissionGroupService *service.PermissionGroupService,
	permissionService *service.PermissionService,

	adminPortalService *service.AdminPortalService,
	taskService *service.TaskService,

	warehouseService *service.WarehouseService,
	locationService *service.LocationService,
	stockQuantService *service.StockQuantService,
	stockLotService   *service.StockLotService,
	stockPickingService *service.StockPickingService,
	purchaseService *service.PurchaseService,
	waveService *service.WaveService,
	pickingTaskService *service.PickingTaskService,
	settingService *service.SettingService,
	sortingService *service.SortingService,
	orderService *service.OrderService,

	approvalRequestService *service.ApprovalRequestService,
	approvalFlowService   *service.ApprovalFlowService,

	productService *service.ProductService,

	authenticationService *service.AuthenticationService,
	loginPolicyService *service.LoginPolicyService,

	dictTypeService *service.DictTypeService,
	dictEntryService *service.DictEntryService,
	languageService *service.LanguageService,

	fileSvc *service.FileService,
	fileTransferService *service.FileTransferService,

	internalMessageService *service.InternalMessageService,
	internalMessageCategoryService *service.InternalMessageCategoryService,
	internalMessageRecipientService *service.InternalMessageRecipientService,

	apiAuditLogService *service.ApiAuditLogService,
	dataAccessAuditLogService *service.DataAccessAuditLogService,
	loginAuditLogService *service.LoginAuditLogService,
	policyEvaluationLogService *service.PolicyEvaluationLogService,
	operationAuditLogService *service.OperationAuditLogService,
	permissionAuditLogService *service.PermissionAuditLogService,

	// register:rest-param ── append new module service parameters after this line (make register tool anchor, do not delete)
) *http.Server {
	cfg := ctx.GetConfig()

	if cfg == nil || cfg.Server == nil || cfg.Server.Rest == nil {
		return nil
	}

	srv, err := rpc.CreateRestServer(cfg, middlewares...)
	if err != nil {
		panic(err)
	}

	adminV1.RegisterAuthenticationServiceHTTPServer(srv, authenticationService)
	adminV1.RegisterLoginPolicyServiceHTTPServer(srv, loginPolicyService)

	adminV1.RegisterUserProfileServiceHTTPServer(srv, userProfileService)
	adminV1.RegisterUserServiceHTTPServer(srv, userService)
	adminV1.RegisterRoleServiceHTTPServer(srv, roleService)
	adminV1.RegisterTenantServiceHTTPServer(srv, tenantService)
	adminV1.RegisterOrgUnitServiceHTTPServer(srv, orgUnitService)
	adminV1.RegisterPositionServiceHTTPServer(srv, positionService)

	adminV1.RegisterAdminPortalServiceHTTPServer(srv, adminPortalService)
	adminV1.RegisterTaskServiceHTTPServer(srv, taskService)

	adminV1.RegisterWarehouseServiceHTTPServer(srv, warehouseService)
	adminV1.RegisterLocationServiceHTTPServer(srv, locationService)
	adminV1.RegisterStockQuantServiceHTTPServer(srv, stockQuantService)
	adminV1.RegisterStockLotServiceHTTPServer(srv, stockLotService)
	adminV1.RegisterStockPickingServiceHTTPServer(srv, stockPickingService)

	adminV1.RegisterApprovalRequestServiceHTTPServer(srv, approvalRequestService)
	adminV1.RegisterApprovalFlowServiceHTTPServer(srv, approvalFlowService)

	adminV1.RegisterProductServiceHTTPServer(srv, productService)
	adminV1.RegisterPurchaseServiceHTTPServer(srv, purchaseService)
	adminV1.RegisterWaveServiceHTTPServer(srv, waveService)
	adminV1.RegisterOrderServiceHTTPServer(srv, orderService)
	adminV1.RegisterPickingTaskServiceHTTPServer(srv, pickingTaskService)
	adminV1.RegisterSettingServiceHTTPServer(srv, settingService)
	adminV1.RegisterSortingServiceHTTPServer(srv, sortingService)



	adminV1.RegisterDictTypeServiceHTTPServer(srv, dictTypeService)
	adminV1.RegisterDictEntryServiceHTTPServer(srv, dictEntryService)
	adminV1.RegisterLanguageServiceHTTPServer(srv, languageService)

	adminV1.RegisterApiServiceHTTPServer(srv, apiService)
	adminV1.RegisterMenuServiceHTTPServer(srv, menuSvc)
	adminV1.RegisterPermissionGroupServiceHTTPServer(srv, permissionGroupService)
	adminV1.RegisterPermissionServiceHTTPServer(srv, permissionService)

	adminV1.RegisterApiAuditLogServiceHTTPServer(srv, apiAuditLogService)
	adminV1.RegisterDataAccessAuditLogServiceHTTPServer(srv, dataAccessAuditLogService)
	adminV1.RegisterLoginAuditLogServiceHTTPServer(srv, loginAuditLogService)
	adminV1.RegisterOperationAuditLogServiceHTTPServer(srv, operationAuditLogService)
	adminV1.RegisterPermissionAuditLogServiceHTTPServer(srv, permissionAuditLogService)
	adminV1.RegisterPolicyEvaluationLogServiceHTTPServer(srv, policyEvaluationLogService)

	adminV1.RegisterInternalMessageServiceHTTPServer(srv, internalMessageService)
	adminV1.RegisterInternalMessageCategoryServiceHTTPServer(srv, internalMessageCategoryService)
	adminV1.RegisterInternalMessageRecipientServiceHTTPServer(srv, internalMessageRecipientService)

	// Register the file transfer service for handling file upload/download and related features
	// TODO It cannot use the Handler generated by the code generator and must be registered manually. The generated Handler cannot handle file upload/download requests.
	// However, the code produced by the code generator can still be used for OpenAPI.
	registerFileTransferServiceHandler(srv, fileTransferService)
	adminV1.RegisterFileServiceHTTPServer(srv, fileSvc)

	// register:rest-route ── register new module service routes after this line (make register tool anchor, do not delete)

	if cfg.GetServer().GetRest().GetEnableSwagger() {
		swaggerUI.RegisterSwaggerUIServerWithOption(
			srv,
			swaggerUI.WithTitle("Ghost Content Hub Admin API"),
			swaggerUI.WithMemoryData(assets.OpenApiData, "yaml"),
		)
	}

	return srv
}
