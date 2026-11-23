package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/go-kratos/kratos/v2/log"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/aggregator"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data"
	appViewer "github.com/Mikdad-Force/Ghost/pkg/entgo/viewer"

	authenticationV1 "github.com/Mikdad-Force/Ghost/api/gen/go/authentication/service/v1"
	identityV1 "github.com/Mikdad-Force/Ghost/api/gen/go/identity/service/v1"
	inventoryV1 "github.com/Mikdad-Force/Ghost/api/gen/go/inventory/service/v1"
	productV1 "github.com/Mikdad-Force/Ghost/api/gen/go/product/service/v1"

	"github.com/Mikdad-Force/Ghost/pkg/constants"
	permissionV1 "github.com/Mikdad-Force/Ghost/api/gen/go/permission/service/v1"
)

type TenantService struct {
	identityV1.UnimplementedTenantServiceServer

	log *log.Helper

	tenantRepo          *data.TenantRepo
	userRepo            data.UserRepo
	userCredentialsRepo *data.UserCredentialRepo
	roleRepo            *data.RoleRepo
	locationRepo        *data.LocationRepo
	warehouseService    *WarehouseService
	productService      *ProductService
}

func NewTenantService(
	ctx *bootstrap.Context,
	tenantRepo *data.TenantRepo,
	userRepo data.UserRepo,
	userCredentialsRepo *data.UserCredentialRepo,
	roleRepo *data.RoleRepo,
	locationRepo *data.LocationRepo,
	warehouseService *WarehouseService,
	productService *ProductService,
) *TenantService {
	return &TenantService{
		log:                 ctx.NewLoggerHelper("tenant/service/core-service"),
		tenantRepo:          tenantRepo,
		userRepo:            userRepo,
		userCredentialsRepo: userCredentialsRepo,
		roleRepo:            roleRepo,
		locationRepo:        locationRepo,
		warehouseService:    warehouseService,
		productService:      productService,
	}
}

func (s *TenantService) extractRelationIDs(
	tenants []*identityV1.Tenant,
	userSet aggregator.ResourceMap[uint32, *identityV1.User],
) {
	for _, t := range tenants {
		if t.GetAdminUserId() > 0 {
			userSet[t.GetAdminUserId()] = nil
		}
	}
}

func (s *TenantService) fetchRelationInfo(
	ctx context.Context,
	userSet aggregator.ResourceMap[uint32, *identityV1.User],
) error {
	if len(userSet) > 0 {
		userIds := make([]uint32, 0, len(userSet))
		for id := range userSet {
			userIds = append(userIds, id)
		}

		users, err := s.userRepo.ListUsersByIds(ctx, userIds)
		if err != nil {
			s.log.Errorf("query users err: %v", err)
			return err
		}

		for _, u := range users {
			userSet[u.GetId()] = u
		}
	}

	return nil
}

func (s *TenantService) bindRelations(
	tenants []*identityV1.Tenant,
	userSet aggregator.ResourceMap[uint32, *identityV1.User],
) {
	aggregator.Populate(
		tenants,
		userSet,
		func(ou *identityV1.Tenant) uint32 { return ou.GetAdminUserId() },
		func(ou *identityV1.Tenant, r *identityV1.User) {
			ou.AdminUserName = r.Username
		},
	)
}

func (s *TenantService) enrichRelations(ctx context.Context, tenants []*identityV1.Tenant) error {
	var userSet = make(aggregator.ResourceMap[uint32, *identityV1.User])
	s.extractRelationIDs(tenants, userSet)
	if err := s.fetchRelationInfo(ctx, userSet); err != nil {
		return err
	}
	s.bindRelations(tenants, userSet)
	return nil
}

func (s *TenantService) List(ctx context.Context, req *paginationV1.PagingRequest) (*identityV1.ListTenantResponse, error) {
	resp, err := s.tenantRepo.List(ctx, req)
	if err != nil {
		return nil, err
	}

	_ = s.enrichRelations(ctx, resp.Items)

	return resp, nil
}

func (s *TenantService) Count(ctx context.Context, req *paginationV1.PagingRequest) (*identityV1.CountTenantResponse, error) {
	count, err := s.tenantRepo.Count(ctx, req)
	if err != nil {
		return nil, err
	}

	return &identityV1.CountTenantResponse{
		Count: uint64(count),
	}, nil
}

func (s *TenantService) Get(ctx context.Context, req *identityV1.GetTenantRequest) (*identityV1.Tenant, error) {
	resp, err := s.tenantRepo.Get(ctx, req)
	if err != nil {
		return nil, err
	}

	fakeItems := []*identityV1.Tenant{resp}
	_ = s.enrichRelations(ctx, fakeItems)

	return resp, nil
}

// ResolveTenantByDomain resolve a tenant ID by domain.
//
// for the app BFF to resolve tenant_id by Host in anonymous (whitelisted) requests. Only the id is returned; no other fields are mapped
// tenant fields; if no match, return tenant_id=0 so the caller fails closed (reject rather than
// falling back to SystemViewer, to avoid cross-tenant leakage).
func (s *TenantService) ResolveTenantByDomain(ctx context.Context, req *identityV1.ResolveTenantByDomainRequest) (*identityV1.ResolveTenantByDomainResponse, error) {
	if req == nil {
		return nil, identityV1.ErrorBadRequest("invalid parameter")
	}
	tid, err := s.tenantRepo.GetTenantIdByDomain(ctx, req.GetDomain())
	if err != nil {
		return nil, err
	}
	return &identityV1.ResolveTenantByDomainResponse{TenantId: tid}, nil
}

func (s *TenantService) Create(ctx context.Context, req *identityV1.CreateTenantRequest) (*identityV1.Tenant, error) {
	if req == nil || req.Data == nil {
		return nil, identityV1.ErrorBadRequest("invalid parameter")
	}

	var tenant *identityV1.Tenant
	var err error
	if tenant, err = s.tenantRepo.Create(ctx, req.Data); err != nil {
		return nil, err
	}

	return tenant, nil
}

func (s *TenantService) Update(ctx context.Context, req *identityV1.UpdateTenantRequest) (*emptypb.Empty, error) {
	if req == nil || req.Data == nil {
		return nil, identityV1.ErrorBadRequest("invalid parameter")
	}

	if err := s.tenantRepo.Update(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *TenantService) Delete(ctx context.Context, req *identityV1.DeleteTenantRequest) (*emptypb.Empty, error) {
	if err := s.tenantRepo.Delete(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *TenantService) TenantExists(ctx context.Context, req *identityV1.TenantExistsRequest) (*identityV1.TenantExistsResponse, error) {
	return s.tenantRepo.TenantExists(ctx, req)
}

// CreateTenantWithAdminUser create a tenant and its admin user
func (s *TenantService) CreateTenantWithAdminUser(ctx context.Context, req *identityV1.CreateTenantWithAdminUserRequest) (ret *emptypb.Empty, err error) {
	if req == nil || req.Tenant == nil || req.User == nil {
		s.log.Error("invalid parameter: tenant or user is nil", req)
		return nil, identityV1.ErrorBadRequest("invalid parameter")
	}

	// Check if tenant code or admin username already exists
	if _, err = s.tenantRepo.TenantExists(ctx, &identityV1.TenantExistsRequest{
		Code: req.GetTenant().GetCode(),
		Name: req.GetTenant().GetName(),
	}); err != nil {
		s.log.Errorf("check tenant code exists err: %v", err)
		return nil, err
	}

	// Note: no global duplicate check on the admin username is performed here.
	// username is unique only by (tenant_id, username) (see the unique index in ent/schema/user.go),
	// different tenants may use the same username. Previously, global duplicate checks by username caused false conflicts
	// and leaked username existence across tenants in a platform context (tid=0). Per-tenant uniqueness is enforced by the DB unique index.

	tx, err := s.tenantRepo.BeginTx(ctx)
	if err != nil {
		s.log.Errorf("begin tx err: %v", err)
		return nil, err
	}
	defer func() { s.tenantRepo.FinishTx(tx, err) }()

	// CreateTranslation tenant
	var tenant *identityV1.Tenant
	if tenant, err = s.tenantRepo.CreateWithTx(ctx, tx, req.Tenant); err != nil {
		s.log.Errorf("create tenant err: %v", err)
		return nil, err
	}

	req.User.TenantId = tenant.Id

	// copy tenant manager role to tenant
	// operator identity must be derived from the viewer context; ignore the client-supplied operator_user_id,
	// prevent forged audit attribution
	var operatorUserID uint32
	if opID, hasOp := viewerUserIDFromContext(ctx); hasOp {
		operatorUserID = opID
	}
	var role *permissionV1.Role
	if role, err = s.roleRepo.CreateTenantRoleFromTemplate(ctx, tx, tenant.GetId(), operatorUserID); err != nil {
		s.log.Errorf("copy tenant admin role template to tenant err: %v", err)
		return nil, err
	}

	// CreateTranslation tenant admin user
	var adminUser *identityV1.User
	req.User.RoleId = role.Id
	//req.User.Status = identityV1.User_NORMAL.Enum()
	if adminUser, err = s.userRepo.CreateWithTx(ctx, tx, req.User); err != nil {
		s.log.Errorf("create tenant admin user err: %v", err)
		return nil, err
	}

	// CreateTranslation user credential
	if err = s.userCredentialsRepo.CreateWithTx(ctx, tx, &authenticationV1.UserCredential{
		UserId:         adminUser.Id,
		TenantId:       tenant.Id,
		IdentityType:   authenticationV1.UserCredential_USERNAME.Enum(),
		Identifier:     adminUser.Username,
		CredentialType: authenticationV1.UserCredential_PASSWORD_HASH.Enum(),
		Credential:     trans.Ptr(req.GetPassword()),
		IsPrimary:      trans.Ptr(true),
		Status:         authenticationV1.UserCredential_ENABLED.Enum(),
	}); err != nil {
		s.log.Errorf("create tenant admin user credential err: %v", err)
		return nil, err
	}

	// assign admin user id to tenant
	if err = s.tenantRepo.AssignTenantAdmin(ctx, tx, *tenant.Id, *adminUser.Id); err != nil {
		s.log.Errorf("assign admin user id to tenant err: %v", err)
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// SelfRegisterTenant tenant self-registration (public endpoint):
// reuse the full transaction of CreateTenantWithAdminUser (tenant + role cloning + admin + credential + bindings),
// after successful registration, add business onboarding: SUPPLIER/CUSTOMER virtual locations + a default warehouse (automatically with an INTERNAL
// receiving location), so a new tenant can create purchase/sales orders right after registration (backend support for half-day self-service onboarding).
// onboarding failure does not roll back registration (the tenant and admin already exist); it is only logged and can be retried.
func (s *TenantService) SelfRegisterTenant(ctx context.Context, req *identityV1.SelfRegisterTenantRequest) (*emptypb.Empty, error) {
	if req == nil {
		return nil, identityV1.ErrorBadRequest("invalid parameter")
	}

	tenantName := strings.TrimSpace(req.GetTenantName())
	tenantCode := strings.TrimSpace(req.GetTenantCode())
	adminUsername := strings.TrimSpace(req.GetAdminUsername())
	password := req.GetPassword()

	if tenantName == "" || tenantCode == "" {
		return nil, identityV1.ErrorBadRequest("tenant_name and tenant_code are required")
	}
	if adminUsername == "" {
		return nil, identityV1.ErrorBadRequest("admin_username is required")
	}
	if len(password) < 6 {
		return nil, identityV1.ErrorBadRequest("password must be at least 6 characters")
	}

	// self-registered tenants are immediately usable: ON + APPROVED + PAID (matching the demo tenant's shape).
	onStatus := identityV1.Tenant_ON
	paidType := identityV1.Tenant_PAID
	approved := identityV1.Tenant_APPROVED

	userStatus := identityV1.User_NORMAL

	if _, err := s.CreateTenantWithAdminUser(ctx, &identityV1.CreateTenantWithAdminUserRequest{
		Tenant: &identityV1.Tenant{
			Name:        trans.Ptr(tenantName),
			Code:        trans.Ptr(tenantCode),
			Type:        &paidType,
			Status:      &onStatus,
			AuditStatus: &approved,
			Remark:      trans.Ptr("self-registered tenant"),
		},
		User: &identityV1.User{
			Username: trans.Ptr(adminUsername),
			Nickname: trans.Ptr(adminUsername),
			Status:   &userStatus,
		},
		Password: password,
	}); err != nil {
		return nil, err
	}

	// Business onboarding: create virtual locations and a default warehouse under the new tenant's anonymous viewer context.
	tid, err := s.resolveTenantIDByCode(ctx, tenantCode)
	if err != nil {
		// registration has succeeded; missing onboarding data is only logged (can be fixed in admin), without blocking the response.
		s.log.Errorf("self register: resolve tenant id by code failed: %v", err)
	} else {
		tenantCtx := appViewer.NewAnonymousTenantViewerContext(ctx, tid, "self-register")

		if berr := s.locationRepo.CreateSupplierLocation(tenantCtx); berr != nil {
			s.log.Errorf("self register: create supplier location failed: %v", berr)
		}
		if berr := s.locationRepo.CreateCustomerLocation(tenantCtx); berr != nil {
			s.log.Errorf("self register: create customer location failed: %v", berr)
		}
		if berr := s.locationRepo.CreateInventoryLossLocation(tenantCtx); berr != nil {
			s.log.Errorf("self register: create inventory loss location failed: %v", berr)
		}
		if _, berr := s.warehouseService.Create(tenantCtx, &inventoryV1.CreateWarehouseRequest{
			Data: &inventoryV1.Warehouse{
				Code:   trans.Ptr("MAIN"),
				Name:   trans.Ptr("Default Warehouse"),
				Enable: trans.Ptr(true),
				Remark: trans.Ptr("self-registered default warehouse"),
			},
		}); berr != nil {
			s.log.Errorf("self register: create default warehouse failed: %v", berr)
		}

	// Demo data ("out of the box" for a half-day launch): preload a small set of products,
	// so orders can be created right after registration; all are ordinary data and can be renamed/recoded/deleted.
	s.seedDemoData(tenantCtx)
}

	s.log.Infof("self register: tenant %q registered with admin %q", tenantCode, adminUsername)

	return &emptypb.Empty{}, nil
}

// resolveTenantIDByCode look up a tenant ID by code (post-registration onboarding data needs a tenant context).
func (s *TenantService) resolveTenantIDByCode(ctx context.Context, code string) (uint32, error) {
	resp, err := s.tenantRepo.List(ctx, &paginationV1.PagingRequest{
		NoPaging: trans.Ptr(true),
		FilteringType: &paginationV1.PagingRequest_Query{
			Query: fmt.Sprintf(`{"code": "%s"}`, code),
		},
	})
	if err != nil {
		return 0, err
	}
	if len(resp.GetItems()) == 0 {
		return 0, fmt.Errorf("tenant %q not found after registration", code)
	}
	return resp.GetItems()[0].GetId(), nil
}


// seedDemoData demo data onboarding (all soft failures: missing data is only logged, does not block registration).
func (s *TenantService) seedDemoData(tenantCtx context.Context) {
	for _, p := range constants.DemoProducts {
		if _, err := s.productService.Create(tenantCtx, &productV1.CreateProductRequest{
			Data: &productV1.Product{
				Code:   trans.Ptr(p.Code),
				Name:   trans.Ptr(p.Name),
				Spec:   trans.Ptr(p.Spec),
				Unit:   trans.Ptr(p.Unit),
				Enable: trans.Ptr(true),
			},
		}); err != nil {
			s.log.Errorf("self register: seed demo product %s failed: %v", p.Code, err)
		}
	}
}
