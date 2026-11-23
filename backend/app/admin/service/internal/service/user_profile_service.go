package service

import (
	"context"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/protobuf/types/known/emptypb"

	adminV1 "github.com/Mikdad-Force/Ghost/api/gen/go/admin/service/v1"
	authenticationV1 "github.com/Mikdad-Force/Ghost/api/gen/go/authentication/service/v1"
	identityV1 "github.com/Mikdad-Force/Ghost/api/gen/go/identity/service/v1"
	permissionV1 "github.com/Mikdad-Force/Ghost/api/gen/go/permission/service/v1"

	"github.com/Mikdad-Force/Ghost/pkg/middleware/auth"
)

type UserProfileService struct {
	adminV1.UserProfileServiceHTTPServer

	log *log.Helper

	userServiceClient     identityV1.UserServiceClient
	tenantServiceClient   identityV1.TenantServiceClient
	orgUnitServiceClient  identityV1.OrgUnitServiceClient
	positionServiceClient identityV1.PositionServiceClient

	roleServiceClient permissionV1.RoleServiceClient

	userCredentialServiceClient authenticationV1.UserCredentialServiceClient
}

func NewUserProfileService(
	ctx *bootstrap.Context,
	userServiceClient identityV1.UserServiceClient,
	tenantServiceClient identityV1.TenantServiceClient,
	orgUnitServiceClient identityV1.OrgUnitServiceClient,
	positionServiceClient identityV1.PositionServiceClient,
	roleServiceClient permissionV1.RoleServiceClient,
	userCredentialServiceClient authenticationV1.UserCredentialServiceClient,
) *UserProfileService {
	return &UserProfileService{
		log:                         ctx.NewLoggerHelper("user-profile/service/admin-service"),
		userServiceClient:           userServiceClient,
		tenantServiceClient:         tenantServiceClient,
		orgUnitServiceClient:        orgUnitServiceClient,
		positionServiceClient:       positionServiceClient,
		roleServiceClient:           roleServiceClient,
		userCredentialServiceClient: userCredentialServiceClient,
	}
}

func (s *UserProfileService) GetUser(ctx context.Context, _ *emptypb.Empty) (*identityV1.User, error) {
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	resp, err := s.userServiceClient.Get(ctx, &identityV1.GetUserRequest{
		QueryBy: &identityV1.GetUserRequest_Id{
			Id: operator.UserId,
		},
	})
	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (s *UserProfileService) UpdateUser(ctx context.Context, req *identityV1.UpdateUserRequest) (*emptypb.Empty, error) {
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	req.Data.Id = trans.Ptr(operator.UserId)
	req.Id = operator.UserId

	// Self-service updates only allow profile fields; exclude sensitive tenant/identity/permission/audit fields
	// to prevent self-service users from overwriting their tenant, username, or role bindings.
	if req.UpdateMask != nil && len(req.UpdateMask.Paths) > 0 {
		allowed := map[string]struct{}{
			"nickname": {},
			"avatar":   {},
			"realname": {},
			"mobile":   {},
			"email":    {},
			"remark":   {},
			"gender":   {},
		}
		filtered := req.UpdateMask.Paths[:0]
		for _, p := range req.UpdateMask.Paths {
			if _, ok := allowed[p]; ok {
				filtered = append(filtered, p)
			}
		}
		req.UpdateMask.Paths = filtered
	}

	return s.userServiceClient.Update(ctx, req)
}

func (s *UserProfileService) ChangePassword(ctx context.Context, req *identityV1.ChangePasswordRequest) (*emptypb.Empty, error) {
	// Get operator info
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	return s.userCredentialServiceClient.ChangeCredential(ctx, &authenticationV1.ChangeCredentialRequest{
		IdentityType:  authenticationV1.UserCredential_USERNAME,
		Identifier:    operator.GetUsername(),
		OldCredential: req.GetOldPassword(),
		NewCredential: req.GetNewPassword(),
	})
}

// UploadAvatar uploads the current user's avatar (delegates to core UserService, which handles MinIO upload + writing back user.avatar).
func (s *UserProfileService) UploadAvatar(ctx context.Context, req *identityV1.UploadAvatarRequest) (*identityV1.UploadAvatarResponse, error) {
	return s.userServiceClient.UploadAvatar(ctx, req)
}

// DeleteAvatar deletes the current user's avatar (delegates to core UserService to clear user.avatar).
func (s *UserProfileService) DeleteAvatar(ctx context.Context, req *emptypb.Empty) (*emptypb.Empty, error) {
	return s.userServiceClient.DeleteAvatar(ctx, req)
}

// BindContact binds a phone number/email (delegates to core UserService: verifies the code then writes back user.mobile/email).
func (s *UserProfileService) BindContact(ctx context.Context, req *identityV1.BindContactRequest) (*emptypb.Empty, error) {
	return s.userServiceClient.BindContact(ctx, req)
}

// VerifyContact verifies a phone number/email (delegates to core UserService: sends a verification code and establishes a session).
func (s *UserProfileService) VerifyContact(ctx context.Context, req *identityV1.VerifyContactRequest) (*emptypb.Empty, error) {
	return s.userServiceClient.VerifyContact(ctx, req)
}
