package service

import (
	"context"

	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/go-kratos/kratos/v2/log"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	adminV1 "github.com/Mikdad-Force/Ghost/api/gen/go/admin/service/v1"
	authenticationV1 "github.com/Mikdad-Force/Ghost/api/gen/go/authentication/service/v1"
	identityV1 "github.com/Mikdad-Force/Ghost/api/gen/go/identity/service/v1"
	permissionV1 "github.com/Mikdad-Force/Ghost/api/gen/go/permission/service/v1"

	"github.com/Mikdad-Force/Ghost/pkg/middleware/auth"
	"github.com/Mikdad-Force/Ghost/pkg/utils"
)

type UserService struct {
	adminV1.UserServiceHTTPServer

	log *log.Helper

	userServiceClient     identityV1.UserServiceClient
	tenantServiceClient   identityV1.TenantServiceClient
	orgUnitServiceClient  identityV1.OrgUnitServiceClient
	positionServiceClient identityV1.PositionServiceClient

	userCredentialServiceClient authenticationV1.UserCredentialServiceClient
	roleServiceClient           permissionV1.RoleServiceClient
}

func NewUserService(
	ctx *bootstrap.Context,
	userServiceClient identityV1.UserServiceClient,
	tenantServiceClient identityV1.TenantServiceClient,
	orgUnitServiceClient identityV1.OrgUnitServiceClient,
	positionServiceClient identityV1.PositionServiceClient,
	roleServiceClient permissionV1.RoleServiceClient,
	userCredentialServiceClient authenticationV1.UserCredentialServiceClient,
) *UserService {
	svc := &UserService{
		log:                         ctx.NewLoggerHelper("user/service/admin-service"),
		userServiceClient:           userServiceClient,
		tenantServiceClient:         tenantServiceClient,
		orgUnitServiceClient:        orgUnitServiceClient,
		positionServiceClient:       positionServiceClient,
		roleServiceClient:           roleServiceClient,
		userCredentialServiceClient: userCredentialServiceClient,
	}
	svc.init()
	return svc
}

func (s *UserService) init() {
}

func (s *UserService) List(ctx context.Context, req *paginationV1.PagingRequest) (*identityV1.ListUserResponse, error) {
	return s.userServiceClient.List(ctx, req)
}

func (s *UserService) Count(ctx context.Context, req *paginationV1.PagingRequest) (*identityV1.CountUserResponse, error) {
	return s.userServiceClient.Count(ctx, req)
}

func (s *UserService) Get(ctx context.Context, req *identityV1.GetUserRequest) (*identityV1.User, error) {
	resp, err := s.userServiceClient.Get(ctx, req)
	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (s *UserService) Create(ctx context.Context, req *identityV1.CreateUserRequest) (*identityV1.User, error) {
	if req == nil || req.Data == nil {
		return nil, adminV1.ErrorBadRequest("invalid request")
	}

	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	req.Data.CreatedBy = trans.Ptr(operator.GetUserId())
	if operator.GetTenantId() > 0 {
		req.Data.TenantId = operator.TenantId
	}

	// Get the operator's user info
	_, err = s.userServiceClient.Get(ctx, &identityV1.GetUserRequest{
		QueryBy: &identityV1.GetUserRequest_Id{
			Id: req.Data.GetCreatedBy(),
		},
	})
	if err != nil {
		return nil, err
	}

	// RBAC dinonaktifkan: akun boleh dibuat tanpa role.
	req.Data.RoleId = nil
	req.Data.RoleIds = nil

	return s.userServiceClient.Create(ctx, req)
}

func (s *UserService) Update(ctx context.Context, req *identityV1.UpdateUserRequest) (*emptypb.Empty, error) {
	if req == nil || req.Data == nil {
		return nil, adminV1.ErrorBadRequest("invalid request")
	}

	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	// Get the operator's user info
	_, err = s.userServiceClient.Get(ctx, &identityV1.GetUserRequest{
		QueryBy: &identityV1.GetUserRequest_Id{
			Id: operator.GetUserId(),
		},
	})
	if err != nil {
		return nil, err
	}

	req.Data.Id = trans.Ptr(req.GetId())

	req.Data.UpdatedBy = trans.Ptr(operator.GetUserId())
	if req.UpdateMask != nil {
		// Admin Update excludes sensitive fields such as tenant/username/password/creator,
		// which cannot be modified via the generic update path (tenant is forced by the backend based on the operator,
		// username is immutable after creation, password uses a dedicated change-password flow, creator cannot be changed).
		// updated_by is force-injected above.
		req.UpdateMask.Paths = utils.FilterBlacklist(req.UpdateMask.GetPaths(), []string{
			"tenant_id", "username", "password", "created_by",
		})
		req.UpdateMask.Paths = append(req.UpdateMask.Paths, "updated_by")
	}

	if operator.GetTenantId() > 0 {
		req.Data.TenantId = operator.TenantId
	}

	req.Data.Id = trans.Ptr(req.GetId())

	if req.GetPassword() != "" {
		// Look up the target user's current username by ID, avoiding the client-modifiable req.Data.Username
		// (in rename scenarios the new name may not exist yet, or a collision could change someone else's password)
		u, err := s.userServiceClient.Get(ctx, &identityV1.GetUserRequest{
			QueryBy: &identityV1.GetUserRequest_Id{
				Id: req.GetId(),
			},
		})
		if err != nil {
			return nil, err
		}

		if _, err = s.userCredentialServiceClient.ResetCredential(ctx, &authenticationV1.ResetCredentialRequest{
			IdentityType:  authenticationV1.UserCredential_USERNAME,
			Identifier:    u.GetUsername(),
			NewCredential: req.GetPassword(),
			NeedDecrypt:   false,
		}); err != nil {
			s.log.Errorf("reset user password err: %v", err)
			return nil, err
		}
	}

	// RBAC dinonaktifkan: update user tidak mengubah/mewajibkan role.
	return s.userServiceClient.Update(ctx, req)
}

func (s *UserService) Delete(ctx context.Context, req *identityV1.DeleteUserRequest) (*emptypb.Empty, error) {
	if req == nil {
		return nil, adminV1.ErrorBadRequest("invalid request")
	}

	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	req.DeletedBy = trans.Ptr(operator.UserId)

	// Get the operator's user info
	_, err = s.userServiceClient.Get(ctx, &identityV1.GetUserRequest{
		QueryBy: &identityV1.GetUserRequest_Id{
			Id: operator.UserId,
		},
	})
	if err != nil {
		return nil, err
	}

	getRequest := &identityV1.GetUserRequest{
		QueryBy: &identityV1.GetUserRequest_Id{
			Id: operator.UserId,
		},
	}
	switch req.QueryBy.(type) {
	case *identityV1.DeleteUserRequest_Username:
		getRequest.QueryBy = &identityV1.GetUserRequest_Username{
			Username: req.GetUsername(),
		}
	case *identityV1.DeleteUserRequest_Id:
		getRequest.QueryBy = &identityV1.GetUserRequest_Id{
			Id: req.GetId(),
		}
	default:
		return nil, adminV1.ErrorBadRequest("invalid request delete_by")
	}

	var deleteUser *identityV1.User
	deleteUser, err = s.userServiceClient.Get(ctx, getRequest)
	if err != nil {
		return nil, err
	}

	userRoles, err := s.roleServiceClient.GetUserRoles(ctx, &permissionV1.GetUserRolesRequest{
		UserId:         deleteUser.GetId(),
		TenantId:       deleteUser.GetTenantId(),
		IncludeExpired: true,
	})
	if err != nil {
		return nil, err
	}
	var roleIds []uint32
	for _, role := range userRoles.GetBindings() {
		roleIds = append(roleIds, role.GetRoleId())
	}

	if _, err = s.roleServiceClient.UnassignRolesFromUser(ctx, &permissionV1.UnassignRolesFromUserRequest{
		UserId:     deleteUser.GetId(),
		TenantId:   deleteUser.GetTenantId(),
		RoleIds:    roleIds,
		OperatorId: req.GetDeletedBy(),
		Reason:     trans.Ptr("Delete user and revoke role assignments"),
	}); err != nil {
		s.log.Errorf("unassign roles from user err: %v", err)
		return nil, err
	}

	return s.userServiceClient.Delete(ctx, req)
}

func (s *UserService) UserExists(ctx context.Context, req *identityV1.UserExistsRequest) (*identityV1.UserExistsResponse, error) {
	return s.userServiceClient.UserExists(ctx, req)
}

// EditUserPassword changes a user's password
func (s *UserService) EditUserPassword(ctx context.Context, req *identityV1.EditUserPasswordRequest) (*emptypb.Empty, error) {
	// Get operator info and enforce tenant ownership to prevent cross-tenant password resets (account takeover)
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	// Get target user info
	u, err := s.userServiceClient.Get(ctx, &identityV1.GetUserRequest{
		QueryBy: &identityV1.GetUserRequest_Id{
			Id: req.GetUserId(),
		},
	})
	if err != nil {
		return nil, err
	}

	// Platform context (tenant==0) can reset any user; otherwise only users of the same tenant
	if operator.GetTenantId() != 0 && u.GetTenantId() != operator.GetTenantId() {
		return nil, identityV1.ErrorForbidden("cannot reset password of a user in another tenant")
	}

	if _, err = s.userCredentialServiceClient.ResetCredential(ctx, &authenticationV1.ResetCredentialRequest{
		IdentityType:  authenticationV1.UserCredential_USERNAME,
		Identifier:    u.GetUsername(),
		NewCredential: req.GetNewPassword(),
		NeedDecrypt:   false,
	}); err != nil {
		s.log.Errorf("reset user password err: %v", err)
		return nil, err
	}

	return &emptypb.Empty{}, nil
}
