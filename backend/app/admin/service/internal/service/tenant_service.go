package service

import (
	"context"
	"strings"

	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/go-kratos/kratos/v2/log"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"github.com/tx7do/go-utils/captcha"

	adminV1 "github.com/Mikdad-Force/Ghost/api/gen/go/admin/service/v1"
	authenticationV1 "github.com/Mikdad-Force/Ghost/api/gen/go/authentication/service/v1"
	identityV1 "github.com/Mikdad-Force/Ghost/api/gen/go/identity/service/v1"
	permissionV1 "github.com/Mikdad-Force/Ghost/api/gen/go/permission/service/v1"

	"github.com/Mikdad-Force/Ghost/pkg/middleware/auth"
	"github.com/Mikdad-Force/Ghost/pkg/netutil"
)

type TenantService struct {
	adminV1.TenantServiceHTTPServer

	log *log.Helper

	userServiceClient           identityV1.UserServiceClient
	userCredentialServiceClient authenticationV1.UserCredentialServiceClient
	tenantServiceClient         identityV1.TenantServiceClient
	roleServiceClient           permissionV1.RoleServiceClient
	captchaClient               *captcha.Captcha
}

func NewTenantService(
	ctx *bootstrap.Context,
	userServiceClient identityV1.UserServiceClient,
	userCredentialServiceClient authenticationV1.UserCredentialServiceClient,
	tenantServiceClient identityV1.TenantServiceClient,
	roleServiceClient permissionV1.RoleServiceClient,
	captchaClient *captcha.Captcha,
) *TenantService {
	svc := &TenantService{
		log:                         ctx.NewLoggerHelper("tenant/service/admin-service"),
		userServiceClient:           userServiceClient,
		userCredentialServiceClient: userCredentialServiceClient,
		tenantServiceClient:         tenantServiceClient,
		roleServiceClient:           roleServiceClient,
		captchaClient:               captchaClient,
	}

	svc.init()

	return svc
}

func (s *TenantService) init() {
}

func (s *TenantService) List(ctx context.Context, req *paginationV1.PagingRequest) (*identityV1.ListTenantResponse, error) {
	resp, err := s.tenantServiceClient.List(ctx, req)
	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (s *TenantService) Count(ctx context.Context, req *paginationV1.PagingRequest) (*identityV1.CountTenantResponse, error) {
	return s.tenantServiceClient.Count(ctx, req)
}

func (s *TenantService) Get(ctx context.Context, req *identityV1.GetTenantRequest) (*identityV1.Tenant, error) {
	resp, err := s.tenantServiceClient.Get(ctx, req)
	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (s *TenantService) Create(ctx context.Context, req *identityV1.CreateTenantRequest) (*emptypb.Empty, error) {
	if req == nil || req.Data == nil {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}

	// Get operator info
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	req.Data.CreatedBy = trans.Ptr(operator.UserId)

	if _, err = s.tenantServiceClient.Create(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *TenantService) Update(ctx context.Context, req *identityV1.UpdateTenantRequest) (*emptypb.Empty, error) {
	if req == nil || req.Data == nil {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}

	// Get operator info
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	req.Data.Id = trans.Ptr(req.GetId())

	req.Data.UpdatedBy = trans.Ptr(operator.GetUserId())
	if req.UpdateMask != nil {
		req.UpdateMask.Paths = append(req.UpdateMask.Paths, "updated_by")
	}

	return s.tenantServiceClient.Update(ctx, req)
}

func (s *TenantService) Delete(ctx context.Context, req *identityV1.DeleteTenantRequest) (*emptypb.Empty, error) {
	return s.tenantServiceClient.Delete(ctx, req)
}

func (s *TenantService) TenantExists(ctx context.Context, req *identityV1.TenantExistsRequest) (*identityV1.TenantExistsResponse, error) {
	return s.tenantServiceClient.TenantExists(ctx, req)
}

func (s *TenantService) CreateTenantWithAdminUser(ctx context.Context, req *identityV1.CreateTenantWithAdminUserRequest) (*emptypb.Empty, error) {
	if req == nil || req.Tenant == nil || req.User == nil {
		s.log.Error("invalid parameter: tenant or user is nil", req)
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}

	// Get operator info
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	req.Tenant.CreatedBy = trans.Ptr(operator.UserId)
	req.User.CreatedBy = trans.Ptr(operator.UserId)

	req.OperatorUserId = trans.Ptr(operator.GetUserId())

	return s.tenantServiceClient.CreateTenantWithAdminUser(ctx, req)
}

// SelfRegisterTenant tenant self-registration (public endpoint).
// Public endpoints must require a captcha (headers X-Captcha-Id/Value, same mechanism as login) to prevent abuse;
// after validation, delegate to core to create the tenant + admin user + roles + business bootstrap data.
// The captcha switch shares CaptchaEnabled with login (can be disabled in dev).
func (s *TenantService) SelfRegisterTenant(ctx context.Context, req *identityV1.SelfRegisterTenantRequest) (*emptypb.Empty, error) {
	if req == nil {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}

	if CaptchaEnabled && s.captchaClient != nil {
		header := netutil.HeaderFromContext(ctx)
		if header == nil {
			return nil, authenticationV1.ErrorBadRequest("invalid or missing captcha")
		}
		captchaID := strings.TrimSpace(header.Get(headerCaptchaID))
		captchaValue := strings.TrimSpace(header.Get(headerCaptchaValue))
		if captchaID == "" || captchaValue == "" {
			return nil, authenticationV1.ErrorBadRequest("invalid or missing captcha")
		}
		ok, err := s.captchaClient.Verify(ctx, captchaID, captchaValue)
		if err != nil || !ok {
			return nil, authenticationV1.ErrorBadRequest("invalid or missing captcha")
		}
	}

	return s.tenantServiceClient.SelfRegisterTenant(ctx, req)
}
