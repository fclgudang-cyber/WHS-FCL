package data

import (
	"context"
	"errors"
	"strconv"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	entCrud "github.com/tx7do/go-crud/entgo"
	"github.com/tx7do/go-crud/pagination"
	paginationFilter "github.com/tx7do/go-crud/pagination/filter"

	"github.com/tx7do/go-utils/copierutil"
	"github.com/tx7do/go-utils/mapper"
	"github.com/tx7do/go-utils/sliceutil"
	"github.com/tx7do/go-utils/timeutil"
	"github.com/tx7do/go-utils/trans"

	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/predicate"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/user"

	identityV1 "github.com/Mikdad-Force/Ghost/api/gen/go/identity/service/v1"
	permissionV1 "github.com/Mikdad-Force/Ghost/api/gen/go/permission/service/v1"

	"github.com/Mikdad-Force/Ghost/pkg/constants"
	"github.com/Mikdad-Force/Ghost/pkg/utils"
)

type UserRepo interface {
	BeginTx(ctx context.Context) (tx *ent.Tx, err error)
	FinishTx(tx *ent.Tx, err error)
	List(ctx context.Context, req *paginationV1.PagingRequest) (*identityV1.ListUserResponse, error)

	Get(ctx context.Context, req *identityV1.GetUserRequest) (*identityV1.User, error)

	Create(ctx context.Context, req *identityV1.CreateUserRequest) (*identityV1.User, error)
	CreateWithTx(ctx context.Context, tx *ent.Tx, data *identityV1.User) (*identityV1.User, error)

	Update(ctx context.Context, req *identityV1.UpdateUserRequest) error

	Delete(ctx context.Context, req *identityV1.DeleteUserRequest) error

	Count(ctx context.Context, req *paginationV1.PagingRequest) (int, error)

	// CountByTenant count users of a tenant (user quota metering for the billing guard).
	CountByTenant(ctx context.Context, tenantID uint32) (int, error)

	UserExists(ctx context.Context, req *identityV1.UserExistsRequest) (*identityV1.UserExistsResponse, error)

	AssignUserRole(ctx context.Context, data *permissionV1.UserRole) error
	AssignUserRoles(ctx context.Context, userID uint32, datas []*permissionV1.UserRole) error

	AssignUserOrgUnit(ctx context.Context, data *identityV1.UserOrgUnit) error
	AssignUserOrgUnits(ctx context.Context, userID uint32, datas []*identityV1.UserOrgUnit) error

	AssignUserPosition(ctx context.Context, data *identityV1.UserPosition) error
	AssignUserPositions(ctx context.Context, userID uint32, datas []*identityV1.UserPosition) error

	ListUsersByIds(ctx context.Context, ids []uint32) ([]*identityV1.User, error)

	ListRoleIDsByUserID(ctx context.Context, userID uint32) ([]uint32, error)

	ListPositionIDsByUserID(ctx context.Context, userID uint32) ([]uint32, error)

	ListOrgUnitIDsByUserID(ctx context.Context, userID uint32) ([]uint32, error)
	ListUserRelationIDs(ctx context.Context, userID uint32) (roleIDs []uint32, positionIDs []uint32, orgUnitIDs []uint32, err error)

	ListUserIDsByOrgUnitIDs(ctx context.Context, orgUnitIDs []uint32, excludeExpired bool) ([]uint32, error)
	ListUserIDsByPositionIDs(ctx context.Context, positionIDs []uint32, excludeExpired bool) ([]uint32, error)
	ListUserIDsByRoleIDs(ctx context.Context, roleIDs []uint32, excludeExpired bool) ([]uint32, error)
}

type userRepo struct {
	entClient *entCrud.EntClient[*ent.Client]
	log       *log.Helper

	mapper          *mapper.CopierMapper[identityV1.User, ent.User]
	genderConverter *mapper.EnumTypeConverter[identityV1.User_Gender, user.Gender]
	statusConverter *mapper.EnumTypeConverter[identityV1.User_Status, user.Status]

	repository *entCrud.Repository[
		ent.UserQuery, ent.UserSelect,
		ent.UserCreate, ent.UserCreateBulk,
		ent.UserUpdate, ent.UserUpdateOne,
		ent.UserDelete,
		predicate.User,
		identityV1.User, ent.User,
	]

	userRoleRepo     *UserRoleRepo
	userOrgUnitRepo  *UserOrgUnitRepo
	userPositionRepo *UserPositionRepo

	membershipRepo *MembershipRepo
}

func NewUserRepo(
	ctx *bootstrap.Context,
	entClient *entCrud.EntClient[*ent.Client],
	userRoleRepo *UserRoleRepo,
	userOrgUnitRepo *UserOrgUnitRepo,
	userPositionRepo *UserPositionRepo,
	membershipRepo *MembershipRepo,
) UserRepo {
	repo := &userRepo{
		log:              ctx.NewLoggerHelper("user/repo/core-service"),
		entClient:        entClient,
		mapper:           mapper.NewCopierMapper[identityV1.User, ent.User](),
		genderConverter:  mapper.NewEnumTypeConverter[identityV1.User_Gender, user.Gender](identityV1.User_Gender_name, identityV1.User_Gender_value),
		statusConverter:  mapper.NewEnumTypeConverter[identityV1.User_Status, user.Status](identityV1.User_Status_name, identityV1.User_Status_value),
		userRoleRepo:     userRoleRepo,
		userOrgUnitRepo:  userOrgUnitRepo,
		userPositionRepo: userPositionRepo,
		membershipRepo:   membershipRepo,
	}

	repo.init()

	return repo
}

func (r *userRepo) init() {
	r.repository = entCrud.NewRepository[
		ent.UserQuery, ent.UserSelect,
		ent.UserCreate, ent.UserCreateBulk,
		ent.UserUpdate, ent.UserUpdateOne,
		ent.UserDelete,
		predicate.User,
		identityV1.User, ent.User,
	](r.mapper)

	r.mapper.AppendConverters(copierutil.NewTimeStringConverterPair())
	r.mapper.AppendConverters(copierutil.NewTimeTimestamppbConverterPair())

	r.mapper.AppendConverters(r.genderConverter.NewConverterPair())
	r.mapper.AppendConverters(r.statusConverter.NewConverterPair())
}

// Count count users
func (r *userRepo) Count(ctx context.Context, req *paginationV1.PagingRequest) (int, error) {
	builder := r.entClient.Client().User.Query()

	whereSelectors, _, err := r.repository.BuildListSelectorWithPaging(builder, req)
	if len(whereSelectors) != 0 {
		builder.Modify(whereSelectors...)
	}

	count, err := builder.Count(ctx)
	if err != nil {
		r.log.Errorf("query count failed: %s", err.Error())
		return 0, identityV1.ErrorInternalServerError("query count failed")
	}

	return count, nil
}

// queryUserIDsByRelationIDs query user IDs by relation
func (r *userRepo) queryUserIDsByRelationIDs(ctx context.Context, roleIDs []uint32, orgUnitIDs []uint32, positionIDs []uint32) ([]uint32, error) {
	if len(roleIDs) == 0 && len(orgUnitIDs) == 0 && len(positionIDs) == 0 {
		return nil, nil
	}

	switch constants.DefaultUserTenantRelationType {
	default:
		fallthrough
	case constants.UserTenantRelationOneToOne:
		return r.queryUserIDsByRelationIDsUserTenantRelationOneToOne(ctx, roleIDs, orgUnitIDs, positionIDs)
	case constants.UserTenantRelationOneToMany:
		return r.queryUserIDsByRelationIDsUserTenantRelationOneToMany(ctx, roleIDs, orgUnitIDs, positionIDs)
	}
}

// queryUserIDsByRelationIDsUserTenantRelationOneToMany query user IDs by a one-to-many relation
func (r *userRepo) queryUserIDsByRelationIDsUserTenantRelationOneToMany(ctx context.Context, roleIDs []uint32, orgUnitIDs []uint32, positionIDs []uint32) ([]uint32, error) {
	if len(roleIDs) == 0 && len(orgUnitIDs) == 0 && len(positionIDs) == 0 {
		return nil, nil
	}

	var err error

	var orgUnitUserIDs []uint32
	var positionUserIDs []uint32
	var roleUserIDs []uint32

	if len(orgUnitIDs) > 0 {
		orgUnitUserIDs, err = r.membershipRepo.ListUserIDsByOrgUnitIDs(ctx, orgUnitIDs, false)
		if err != nil {
			return nil, err
		}
	}
	if len(positionIDs) > 0 {
		positionUserIDs, err = r.membershipRepo.ListUserIDsByPositionIDs(ctx, positionIDs, false)
		if err != nil {
			return nil, err
		}
	}
	if len(roleIDs) > 0 {
		roleUserIDs, err = r.membershipRepo.ListUserIDsByRoleIDs(ctx, roleIDs, false)
		if err != nil {
			return nil, err
		}
	}

	// collect all non-empty lists for intersection
	lists := make([][]uint32, 0, 3)
	if orgUnitUserIDs != nil {
		lists = append(lists, orgUnitUserIDs)
	}
	if positionUserIDs != nil {
		lists = append(lists, positionUserIDs)
	}
	if roleUserIDs != nil {
		lists = append(lists, roleUserIDs)
	}

	// if there are no actual lists (e.g. the query was skipped because the ids were empty), return empty
	if len(lists) == 0 {
		return []uint32{}, nil
	}

	// intersect step by step
	result := lists[0]
	for i := 1; i < len(lists); i++ {
		result = sliceutil.Intersection(result, lists[i])
		if len(result) == 0 {
			break
		}
	}

	return result, nil
}

// queryUserIDsByRelationIDsUserTenantRelationOneToOne query user IDs by a one-to-one relation
func (r *userRepo) queryUserIDsByRelationIDsUserTenantRelationOneToOne(ctx context.Context, roleIDs []uint32, orgUnitIDs []uint32, positionIDs []uint32) ([]uint32, error) {
	if len(roleIDs) == 0 && len(orgUnitIDs) == 0 && len(positionIDs) == 0 {
		return nil, nil
	}

	var err error

	var orgUnitUserIDs []uint32
	var positionUserIDs []uint32
	var roleUserIDs []uint32
	if len(orgUnitIDs) > 0 {
		orgUnitUserIDs, err = r.userOrgUnitRepo.ListUserIDsByOrgUnitIDs(ctx, orgUnitIDs, false)
		if err != nil {
			return nil, err
		}
	}
	if len(positionIDs) > 0 {
		positionUserIDs, err = r.userPositionRepo.ListUserIDsByPositionIDs(ctx, positionIDs, false)
		if err != nil {
			return nil, err
		}
	}
	if len(roleIDs) > 0 {
		roleUserIDs, err = r.userRoleRepo.ListUserIDsByRoleIDs(ctx, roleIDs, false)
		if err != nil {
			return nil, err
		}
	}

	// collect all non-empty lists for intersection
	lists := make([][]uint32, 0, 3)
	if orgUnitUserIDs != nil {
		lists = append(lists, orgUnitUserIDs)
	}
	if positionUserIDs != nil {
		lists = append(lists, positionUserIDs)
	}
	if roleUserIDs != nil {
		lists = append(lists, roleUserIDs)
	}

	// if there are no actual lists (e.g. the query was skipped because the ids were empty), return empty
	if len(lists) == 0 {
		return []uint32{}, nil
	}

	// intersect step by step
	result := lists[0]
	for i := 1; i < len(lists); i++ {
		result = sliceutil.Intersection(result, lists[i])
		if len(result) == 0 {
			break
		}
	}

	return result, nil
}

// List list users
func (r *userRepo) List(ctx context.Context, req *paginationV1.PagingRequest) (*identityV1.ListUserResponse, error) {
	if req == nil {
		return nil, identityV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().Debug().User.Query()

	filterExpr, err := paginationFilter.ConvertFilterByPagingRequest(req)
	if err != nil {
		r.log.Errorf("convert filter by paging request failed: %s", err.Error())
		return nil, err
	}

	excludeConditions := pagination.FilterFields(filterExpr, []string{
		"org_unit_id", "org_unit_ids",
		"position_id", "position_ids",
		"role_id", "role_ids",
	})

	var orgUnitIDs []uint32
	var positionIDs []uint32
	var roleIDs []uint32
	for _, cond := range excludeConditions {
		//r.log.Debugf("excluding filter condition: field=%s operator=%s value=%v", cond.GetField(), cond.GetOp(), cond.GetValue())

		var val uint64
		switch cond.GetField() {
		case "org_unit_id":
			if val, err = strconv.ParseUint(cond.GetValue(), 10, 64); err == nil {
				orgUnitIDs = append(orgUnitIDs, uint32(val))
			} else {
				r.log.Errorf("parse org_unit_id value failed: %s", err.Error())
			}
		case "org_unit_ids":
			for _, v := range cond.GetValues() {
				if val, err = strconv.ParseUint(v, 10, 64); err == nil {
					orgUnitIDs = append(orgUnitIDs, uint32(val))
				} else {
					r.log.Errorf("parse org_unit_ids value failed: %s", err.Error())
				}
			}

		case "position_id":
			if val, err = strconv.ParseUint(cond.GetValue(), 10, 64); err == nil {
				positionIDs = append(positionIDs, uint32(val))
			} else {
				r.log.Errorf("parse position_id value failed: %s", err.Error())
			}
		case "position_ids":
			for _, v := range cond.GetValues() {
				if val, err = strconv.ParseUint(v, 10, 64); err == nil {
					positionIDs = append(positionIDs, uint32(val))
				} else {
					r.log.Errorf("parse position_ids value failed: %s", err.Error())
				}
			}

		case "role_id":
			if val, err = strconv.ParseUint(cond.GetValue(), 10, 64); err == nil {
				roleIDs = append(roleIDs, uint32(val))
			} else {
				r.log.Errorf("parse role_id value failed: %s", err.Error())
			}
		case "role_ids":
			for _, v := range cond.GetValues() {
				if val, err = strconv.ParseUint(v, 10, 64); err == nil {
					roleIDs = append(roleIDs, uint32(val))
				} else {
					r.log.Errorf("parse role_ids value failed: %s", err.Error())
				}
			}
		}
	}

	var mergedUserIDs []uint32
	mergedUserIDs, err = r.queryUserIDsByRelationIDs(ctx, roleIDs, orgUnitIDs, positionIDs)
	if err != nil {
		r.log.Errorf("query user ids by relation ids failed: %s", err.Error())
		return nil, err
	}

	//r.log.Debugf("filtered user ids by relation ids: [%v] [%v] [%v] [%v]", roleIDs, orgUnitIDs, positionIDs, mergedUserIDs)

	hasRelationFilter := len(roleIDs) > 0 || len(orgUnitIDs) > 0 || len(positionIDs) > 0
	if hasRelationFilter && len(mergedUserIDs) == 0 {
		// if there is a relation filter but no matching user IDs, return an empty result directly
		return &identityV1.ListUserResponse{Total: 0, Items: nil}, nil
	}

	if len(mergedUserIDs) > 0 {
		filterExpr.Conditions = append(filterExpr.Conditions, &paginationV1.FilterCondition{
			Field: "id",
			Op:    paginationV1.Operator_IN,
			Values: func() []string {
				values := make([]string, 0, len(mergedUserIDs))
				for _, id := range mergedUserIDs {
					values = append(values, strconv.FormatUint(uint64(id), 10))
				}
				return values
			}(),
		})
	}

	req.FilteringType = &paginationV1.PagingRequest_FilterExpr{FilterExpr: filterExpr}

	ret, err := r.repository.ListWithPaging(ctx, builder, builder.Clone(), req)
	if err != nil {
		return nil, err
	}
	if ret == nil {
		return &identityV1.ListUserResponse{Total: 0, Items: nil}, nil
	}

	resp := &identityV1.ListUserResponse{
		Total: ret.Total,
		Items: ret.Items,
	}

	for _, item := range resp.Items {
		roleIDs, positionIDs, orgUnitIDs, err = r.ListUserRelationIDs(ctx, item.GetId())
		if err != nil {
			r.log.Errorf("list user relation ids failed: %s", err.Error())
			continue
		}
		item.RoleIds = roleIDs
		item.PositionIds = positionIDs
		item.OrgUnitIds = orgUnitIDs

		//r.log.Debugf("user id=%d role_ids=%v position_ids=%v org_unit_ids=%v", item.GetId(), roleIDs, positionIDs, orgUnitIDs)
	}

	return resp, nil
}

// Get get a user
func (r *userRepo) Get(ctx context.Context, req *identityV1.GetUserRequest) (*identityV1.User, error) {
	if req == nil {
		return nil, identityV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().User.Query()

	var whereCond []func(s *sql.Selector)
	switch req.QueryBy.(type) {
	case *identityV1.GetUserRequest_Id:
		whereCond = append(whereCond, user.IDEQ(req.GetId()))
	case *identityV1.GetUserRequest_Username:
		// username is unique only by (tenant_id, username); querying by username in a platform context (tid=0)
		// would match rows across tenants causing .Only() to report not singular, and would leak other tenants' users.
		// Querying by username is only allowed in a named tenant context (tid>0).
		if _, hasTenant := maybeTenantFromViewer(ctx); !hasTenant {
			return nil, identityV1.ErrorBadRequest("tenant scope required to query user by username")
		}
		whereCond = append(whereCond, user.UsernameEQ(req.GetUsername()))
	default:
		whereCond = append(whereCond, user.IDEQ(req.GetId()))
	}

	dto, err := r.repository.Get(ctx, builder, req.GetViewMask(), whereCond...)
	if err != nil {
		return nil, err
	}

	roleIDs, positionIDs, orgUnitIDs, err := r.ListUserRelationIDs(ctx, dto.GetId())
	if err != nil {
		r.log.Errorf("list user relation ids failed: %s", err.Error())
	}
	dto.RoleIds = roleIDs
	dto.PositionIds = positionIDs
	dto.OrgUnitIds = orgUnitIDs

	r.log.Debugf("get user id=%d role_ids=%v position_ids=%v org_unit_ids=%v", dto.GetId(), roleIDs, positionIDs, orgUnitIDs)

	return dto, err
}

// Create create a user
func (r *userRepo) Create(ctx context.Context, req *identityV1.CreateUserRequest) (dto *identityV1.User, err error) {
	if req == nil || req.Data == nil {
		return nil, identityV1.ErrorBadRequest("invalid parameter")
	}

	var tx *ent.Tx
	tx, err = r.entClient.Client().Tx(ctx)
	if err != nil {
		r.log.Errorf("start transaction failed: %s", err.Error())
		return nil, identityV1.ErrorInternalServerError("start transaction failed")
	}
	defer func() {
		if err != nil {
			if rollbackErr := tx.Rollback(); rollbackErr != nil {
				r.log.Errorf("transaction rollback failed: %s", rollbackErr.Error())
			}
			return
		}
		if commitErr := tx.Commit(); commitErr != nil {
			r.log.Errorf("transaction commit failed: %s", commitErr.Error())
			err = identityV1.ErrorInternalServerError("transaction commit failed")
		}
	}()

	return r.CreateWithTx(ctx, tx, req.GetData())
}

// CreateWithTx create a user in a transaction
func (r *userRepo) CountByTenant(ctx context.Context, tenantID uint32) (int, error) {
	if tenantID == 0 {
		return 0, nil
	}
	return r.entClient.Client().User.Query().
		Where(user.TenantIDEQ(tenantID)).
		Count(ctx)
}

func (r *userRepo) CreateWithTx(ctx context.Context, tx *ent.Tx, data *identityV1.User) (dto *identityV1.User, err error) {
	if data == nil {
		return nil, identityV1.ErrorBadRequest("invalid parameter")
	}

	builder := tx.User.Create().
		SetNillableTenantID(data.TenantId).
		SetNillableUsername(data.Username).
		SetNillableNickname(data.Nickname).
		SetNillableRealname(data.Realname).
		SetNillableAvatar(data.Avatar).
		SetNillableEmail(data.Email).
		SetNillableMobile(data.Mobile).
		SetNillableTelephone(data.Telephone).
		SetNillableRegion(data.Region).
		SetNillableAddress(data.Address).
		SetNillableDescription(data.Description).
		SetNillableRemark(data.Remark).
		SetNillableLastLoginAt(timeutil.TimestamppbToTime(data.LastLoginAt)).
		SetNillableLockedUntil(timeutil.TimestamppbToTime(data.LockedUntil)).
		SetNillableLastLoginIP(data.LastLoginIp).
		SetNillableGender(r.genderConverter.ToEntity(data.Gender)).
		SetNillableStatus(r.statusConverter.ToEntity(data.Status)).
		SetNillableCreatedBy(data.CreatedBy).
		SetCreatedAt(time.Now())

	if data.Id != nil {
		builder.SetID(data.GetId())
	}

	var entity *ent.User
	if entity, err = builder.Save(ctx); err != nil {
		r.log.Errorf("insert user failed: %s", err.Error())
		return nil, identityV1.ErrorInternalServerError("insert user failed")
	}

	if data.GetRoleId() > 0 {
		data.RoleIds = append(data.RoleIds, data.GetRoleId())
	}
	if data.GetOrgUnitId() > 0 {
		data.OrgUnitIds = append(data.OrgUnitIds, data.GetOrgUnitId())
	}
	if data.GetPositionId() > 0 {
		data.PositionIds = append(data.PositionIds, data.GetPositionId())
	}

	switch constants.DefaultUserTenantRelationType {
	case constants.UserTenantRelationNone, constants.UserTenantRelationOneToOne:
		if err = r.assignUserRelations(ctx, tx,
			data.GetTenantId(), entity.ID,
			data.GetRoleIds(),
			data.GetOrgUnitIds(),
			data.GetPositionIds()); err != nil {
			return nil, err
		}
	case constants.UserTenantRelationOneToMany:
		if err = r.assignMembershipRelations(ctx, tx,
			data.GetTenantId(), entity.ID,
			data.GetRoleIds(),
			data.GetOrgUnitIds(),
			data.GetPositionIds()); err != nil {
			return nil, err
		}
	}

	return r.mapper.ToDTO(entity), nil
}

// BeginTx start a database transaction and return the transaction object.
// the caller must use a named return value err and call FinishTx(tx, err) in a defer.
// FinishTx rollback or commit based on the caller's err — at this point err reflects
// the calling function's final error state, not BeginTx's own err.
func (r *userRepo) BeginTx(ctx context.Context) (tx *ent.Tx, err error) {
	tx, err = r.entClient.Client().Tx(ctx)
	if err != nil {
		r.log.Errorf("start transaction failed: %s", err.Error())
		return nil, identityV1.ErrorInternalServerError("start transaction failed")
	}
	return tx, nil
}

// FinishTx rollback or commit the transaction based on whether err is nil.
// err must be the caller function's named return value passed via defer — this way Go's deferred evaluation
// read the final value of err when the function returns.
func (r *userRepo) FinishTx(tx *ent.Tx, err error) {
	if tx == nil {
		return
	}
	if err != nil {
		if rollbackErr := tx.Rollback(); rollbackErr != nil {
			r.log.Errorf("transaction rollback failed: %s", rollbackErr.Error())
		}
		return
	}
	if commitErr := tx.Commit(); commitErr != nil {
		r.log.Errorf("transaction commit failed: %s", commitErr.Error())
	}
}

// Update update a user
func (r *userRepo) Update(ctx context.Context, req *identityV1.UpdateUserRequest) (err error) {
	if req == nil || req.Data == nil {
		return identityV1.ErrorBadRequest("invalid parameter")
	}

	// create if not exists
	if req.GetAllowMissing() {
		var existResp *identityV1.UserExistsResponse
		existResp, err = r.UserExists(ctx, &identityV1.UserExistsRequest{
			QueryBy: &identityV1.UserExistsRequest_Id{Id: req.GetData().GetId()},
		})
		if err != nil {
			return err
		}
		if !existResp.Exist {
			createReq := &identityV1.CreateUserRequest{Data: req.Data}
			createReq.Data.CreatedBy = createReq.Data.UpdatedBy
			createReq.Data.UpdatedBy = nil
			_, err = r.Create(ctx, createReq)
			return err
		}
	}

	var tx *ent.Tx
	tx, err = r.entClient.Client().Tx(ctx)
	if err != nil {
		r.log.Errorf("start transaction failed: %s", err.Error())
		return identityV1.ErrorInternalServerError("start transaction failed")
	}
	defer func() {
		if err != nil {
			if rollbackErr := tx.Rollback(); rollbackErr != nil {
				r.log.Errorf("transaction rollback failed: %s", rollbackErr.Error())
			}
			return
		}
		if commitErr := tx.Commit(); commitErr != nil {
			r.log.Errorf("transaction commit failed: %s", commitErr.Error())
			err = identityV1.ErrorInternalServerError("transaction commit failed")
		}
	}()

	var roleIds []uint32
	if len(req.Data.GetRoleIds()) > 0 {
		roleIds = req.Data.GetRoleIds()
	}
	if req.Data.RoleId != nil && *req.Data.RoleId > 0 {
		roleIds = append(roleIds, *req.Data.RoleId)
	}
	roleIds = sliceutil.Unique(roleIds)

	var orgUnitIds []uint32
	if len(req.Data.GetOrgUnitIds()) > 0 {
		orgUnitIds = req.Data.GetOrgUnitIds()
	}
	if req.Data.OrgUnitId != nil && *req.Data.OrgUnitId > 0 {
		orgUnitIds = append(orgUnitIds, *req.Data.OrgUnitId)
	}
	orgUnitIds = sliceutil.Unique(orgUnitIds)

	var positionIds []uint32
	if len(req.Data.GetPositionIds()) > 0 {
		positionIds = req.Data.GetPositionIds()
	}
	if req.Data.PositionId != nil && *req.Data.PositionId > 0 {
		positionIds = append(positionIds, *req.Data.PositionId)
	}
	positionIds = sliceutil.Unique(positionIds)

	req.GetUpdateMask().Paths = utils.FilterBlacklist(req.GetUpdateMask().Paths, []string{
		"role_ids",
		"position_ids",
		"org_unit_ids",
		// auth/session/lock status are server-managed fields and cannot be set by clients via Update
		"last_login_at",
		"last_login_ip",
		"locked_until",
		"status",
	})

	var entity *identityV1.User
	builder := tx.User.UpdateOneID(req.GetId())
	// tenant scope: only update users of this tenant, to avoid modifying others' accounts across tenants
	if tid, hasTenant := maybeTenantFromViewer(ctx); hasTenant {
		builder.Where(user.TenantIDEQ(tid))
	}
	callerUserID, hasUser := viewerUserIDFromContext(ctx)
	entity, err = r.repository.UpdateOne(ctx, builder, req.Data, req.GetUpdateMask(),
		func(dto *identityV1.User) {
			builder.
				SetNillableNickname(req.Data.Nickname).
				SetNillableRealname(req.Data.Realname).
				SetNillableAvatar(req.Data.Avatar).
				SetNillableEmail(req.Data.Email).
				SetNillableMobile(req.Data.Mobile).
				SetNillableTelephone(req.Data.Telephone).
				SetNillableRegion(req.Data.Region).
				SetNillableAddress(req.Data.Address).
				SetNillableDescription(req.Data.Description).
				SetNillableRemark(req.Data.Remark).
				SetNillableGender(r.genderConverter.ToEntity(req.Data.Gender)).
				SetUpdatedAt(time.Now())
			// updated_by is forced to the caller's identity to keep audit attribution truthful; client values are ignored
			if hasUser {
				builder.SetUpdatedBy(callerUserID)
			}
		},
		func(s *sql.Selector) {
			s.Where(sql.EQ(user.FieldID, req.GetId()))
		},
	)

	switch constants.DefaultUserTenantRelationType {
	case constants.UserTenantRelationNone, constants.UserTenantRelationOneToOne:
		if err = r.assignUserRelations(ctx, tx,
			entity.GetTenantId(),
			req.GetId(),
			roleIds,
			orgUnitIds,
			positionIds); err != nil {
			return err
		}
	case constants.UserTenantRelationOneToMany:
		if err = r.assignMembershipRelations(ctx, tx,
			entity.GetTenantId(),
			req.GetId(),
			roleIds,
			orgUnitIds,
			positionIds); err != nil {
			return err
		}
	}

	return err
}

// Delete delete a user
func (r *userRepo) Delete(ctx context.Context, req *identityV1.DeleteUserRequest) (err error) {
	var existResp *identityV1.UserExistsResponse
	existReq := &identityV1.UserExistsRequest{}
	switch req.QueryBy.(type) {
	default:
	case *identityV1.DeleteUserRequest_Id:
		existReq.QueryBy = &identityV1.UserExistsRequest_Id{Id: req.GetId()}
	case *identityV1.DeleteUserRequest_Username:
		existReq.QueryBy = &identityV1.UserExistsRequest_Username{Username: req.GetUsername()}
	}
	existResp, err = r.UserExists(ctx, existReq)
	if err != nil {
		return err
	}
	if !existResp.Exist {
		return identityV1.ErrorNotFound("user not found")
	}

	var tx *ent.Tx
	tx, err = r.entClient.Client().Tx(ctx)
	if err != nil {
		r.log.Errorf("start transaction failed: %s", err.Error())
		return identityV1.ErrorInternalServerError("start transaction failed")
	}
	defer func() {
		if err != nil {
			if rollbackErr := tx.Rollback(); rollbackErr != nil {
				r.log.Errorf("transaction rollback failed: %s", rollbackErr.Error())
			}
			return
		}
		if commitErr := tx.Commit(); commitErr != nil {
			r.log.Errorf("transaction commit failed: %s", commitErr.Error())
			err = identityV1.ErrorInternalServerError("transaction commit failed")
		}
	}()

	builder := tx.User.Delete()

	switch req.QueryBy.(type) {
	case *identityV1.DeleteUserRequest_Id:
		builder.Where(user.IDEQ(req.GetId()))
		// tenant scope: only delete users of this tenant, to avoid deleting others' accounts across tenants
		if tid, hasTenant := maybeTenantFromViewer(ctx); hasTenant {
			builder.Where(user.TenantIDEQ(tid))
		}
	case *identityV1.DeleteUserRequest_Username:
		// username is unique only by (tenant_id, username); deleting by username in a platform context (tid=0)
		// would delete same-named users across all tenants. Deleting by username is only allowed in a named tenant context (tid>0).
		// (Delete does not go through the Querier interceptor, so tenant filtering must be added explicitly)
		tid, hasTenant := maybeTenantFromViewer(ctx)
		if !hasTenant {
			return identityV1.ErrorBadRequest("tenant scope required to delete user by username")
		}
		builder.Where(user.UsernameEQ(req.GetUsername()), user.TenantIDEQ(tid))
	default:
		builder.Where(user.IDEQ(req.GetId()))
		// tenant scope: only delete users of this tenant, to avoid deleting others' accounts across tenants
		if tid, hasTenant := maybeTenantFromViewer(ctx); hasTenant {
			builder.Where(user.TenantIDEQ(tid))
		}
	}

	if _, err = builder.Exec(ctx); err != nil {
		if ent.IsNotFound(err) {
			return identityV1.ErrorNotFound("user not found")
		}

		r.log.Errorf("delete one data failed: %s", err.Error())

		return identityV1.ErrorInternalServerError("delete failed")
	}

	switch constants.DefaultUserTenantRelationType {
	case constants.UserTenantRelationNone, constants.UserTenantRelationOneToOne:
		if err = r.removeUserRelations(ctx, tx, req.GetId()); err != nil {
			return err
		}
	case constants.UserTenantRelationOneToMany:
		if err = r.removeMembershipRelations(ctx, tx, req.GetId()); err != nil {
			return err
		}
	}

	return nil
}

// removeUserRelations remove user relations
func (r *userRepo) removeUserRelations(ctx context.Context, tx *ent.Tx, userID uint32) error {
	var errs []error
	if err := r.userRoleRepo.CleanRelationsByUserID(ctx, tx, userID); err != nil {
		r.log.Errorf("clean user role relations failed: %s", err.Error())
		errs = append(errs, err)
	}
	if err := r.userOrgUnitRepo.CleanRelationsByUserID(ctx, tx, userID); err != nil {
		r.log.Errorf("clean user org unit relations failed: %s", err.Error())
		errs = append(errs, err)
	}
	if err := r.userPositionRepo.CleanRelationsByUserID(ctx, tx, userID); err != nil {
		r.log.Errorf("clean user position relations failed: %s", err.Error())
		errs = append(errs, err)
	}
	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	return nil
}

// removeMembershipRelations remove user relations (via Membership associations)
func (r *userRepo) removeMembershipRelations(ctx context.Context, tx *ent.Tx, userID uint32) error {
	if err := r.membershipRepo.CleanRelationsByUserID(ctx, tx, userID); err != nil {
		r.log.Errorf("clean user membership relations failed: %s", err.Error())
		return err
	}
	return nil
}

// UserExists check whether a user exists
func (r *userRepo) UserExists(ctx context.Context, req *identityV1.UserExistsRequest) (*identityV1.UserExistsResponse, error) {
	builder := r.entClient.Client().User.Query()

	switch req.QueryBy.(type) {
	case *identityV1.UserExistsRequest_Id:
		builder.Where(user.IDEQ(req.GetId()))
	case *identityV1.UserExistsRequest_Username:
		// username is unique only by (tenant_id, username); checking existence by username in a platform context (tid=0)
		// would leak across tenants (true if any tenant has the same name). Querying is only allowed in a named tenant context (tid>0).
		if _, hasTenant := maybeTenantFromViewer(ctx); !hasTenant {
			return &identityV1.UserExistsResponse{Exist: false}, identityV1.ErrorBadRequest("tenant scope required to check user exists by username")
		}
		builder.Where(user.UsernameEQ(req.GetUsername()))
	default:
		return &identityV1.UserExistsResponse{
			Exist: false,
		}, identityV1.ErrorBadRequest("invalid query by type")
	}

	exist, err := builder.Exist(ctx)
	if err != nil {
		r.log.Errorf("query exist failed: %s", err.Error())
		return &identityV1.UserExistsResponse{
			Exist: false,
		}, identityV1.ErrorInternalServerError("query exist failed")
	}

	return &identityV1.UserExistsResponse{
		Exist: exist,
	}, nil
}

// assignMembershipRelations assign user relations (via Membership associations)
func (r *userRepo) assignMembershipRelations(ctx context.Context, tx *ent.Tx,
	tenantID, userID uint32,
	roleIDs, orgUnitIDs, positionIDs []uint32,
) error {
	now := time.Now()
	err := r.membershipRepo.AssignTenantMembershipWithTx(ctx, tx, &identityV1.Membership{
		TenantId:   trans.Ptr(tenantID),
		UserId:     trans.Ptr(userID),
		Status:     identityV1.Membership_ACTIVE.Enum(),
		IsPrimary:  trans.Ptr(true),
		AssignedAt: timeutil.TimeToTimestamppb(&now),

		RoleIds:     roleIDs,
		OrgUnitIds:  orgUnitIDs,
		PositionIds: positionIDs,
	})
	if err != nil {
		return err
	}

	return nil
}

// assignUserRelations assign user relations
func (r *userRepo) assignUserRelations(ctx context.Context, tx *ent.Tx,
	tenantID, userID uint32,
	roleIDs, orgUnitIDs, positionIDs []uint32,
) (err error) {
	if len(roleIDs) == 0 && len(orgUnitIDs) == 0 && len(positionIDs) == 0 {
		return nil
	}

	now := time.Now()

	if len(roleIDs) > 0 {
		roleIDs = sliceutil.Unique(roleIDs)
		var userRoles []*permissionV1.UserRole
		for _, roleID := range roleIDs {
			userRoles = append(userRoles, &permissionV1.UserRole{
				TenantId:   trans.Ptr(tenantID),
				UserId:     trans.Ptr(userID),
				RoleId:     trans.Ptr(roleID),
				Status:     permissionV1.UserRole_ACTIVE.Enum(),
				IsPrimary:  trans.Ptr(true),
				AssignedAt: timeutil.TimeToTimestamppb(&now),
			})
		}
		if err = r.userRoleRepo.AssignUserRoles(ctx, tx, userID, userRoles); err != nil {
			return err
		}
	}
	if len(orgUnitIDs) > 0 {
		orgUnitIDs = sliceutil.Unique(orgUnitIDs)
		//r.log.Debugf("assigning org unit ids: %v", orgUnitIDs)
		var userOrgUnits []*identityV1.UserOrgUnit
		for _, orgUnitID := range orgUnitIDs {
			userOrgUnits = append(userOrgUnits, &identityV1.UserOrgUnit{
				TenantId:   trans.Ptr(tenantID),
				UserId:     trans.Ptr(userID),
				OrgUnitId:  trans.Ptr(orgUnitID),
				Status:     identityV1.UserOrgUnit_ACTIVE.Enum(),
				IsPrimary:  trans.Ptr(true),
				AssignedAt: timeutil.TimeToTimestamppb(&now),
			})
		}
		if err = r.userOrgUnitRepo.AssignUserOrgUnits(ctx, tx, userID, userOrgUnits); err != nil {
			return err
		}
	}
	if len(positionIDs) > 0 {
		positionIDs = sliceutil.Unique(positionIDs)
		//r.log.Debugf("assigning position ids: %v", positionIDs)
		var userPositions []*identityV1.UserPosition
		for _, positionID := range positionIDs {
			userPositions = append(userPositions, &identityV1.UserPosition{
				TenantId:   trans.Ptr(tenantID),
				UserId:     trans.Ptr(userID),
				PositionId: trans.Ptr(positionID),
				Status:     identityV1.UserPosition_ACTIVE.Enum(),
				IsPrimary:  trans.Ptr(true),
				AssignedAt: timeutil.TimeToTimestamppb(&now),
			})
		}
		if err = r.userPositionRepo.AssignUserPositions(ctx, tx, userID, userPositions); err != nil {
			return err
		}
	}

	return nil
}

// AssignUserRole assign a role
func (r *userRepo) AssignUserRole(ctx context.Context, data *permissionV1.UserRole) (err error) {
	var tx *ent.Tx
	tx, err = r.entClient.Client().Tx(ctx)
	if err != nil {
		r.log.Errorf("start transaction failed: %s", err.Error())
		return identityV1.ErrorInternalServerError("start transaction failed")
	}
	defer func() {
		if err != nil {
			if rollbackErr := tx.Rollback(); rollbackErr != nil {
				r.log.Errorf("transaction rollback failed: %s", rollbackErr.Error())
			}
			return
		}
		if commitErr := tx.Commit(); commitErr != nil {
			r.log.Errorf("transaction commit failed: %s", commitErr.Error())
			err = identityV1.ErrorInternalServerError("transaction commit failed")
		}
	}()

	return r.userRoleRepo.AssignUserRole(ctx, tx, data)
}

// AssignUserRoles assign roles
func (r *userRepo) AssignUserRoles(ctx context.Context, userID uint32, datas []*permissionV1.UserRole) (err error) {
	var tx *ent.Tx
	tx, err = r.entClient.Client().Tx(ctx)
	if err != nil {
		r.log.Errorf("start transaction failed: %s", err.Error())
		return identityV1.ErrorInternalServerError("start transaction failed")
	}
	defer func() {
		if err != nil {
			if rollbackErr := tx.Rollback(); rollbackErr != nil {
				r.log.Errorf("transaction rollback failed: %s", rollbackErr.Error())
			}
			return
		}
		if commitErr := tx.Commit(); commitErr != nil {
			r.log.Errorf("transaction commit failed: %s", commitErr.Error())
			err = identityV1.ErrorInternalServerError("transaction commit failed")
		}
	}()

	return r.userRoleRepo.AssignUserRoles(ctx, tx, userID, datas)
}

// AssignUserOrgUnit assign an org unit to a user
func (r *userRepo) AssignUserOrgUnit(ctx context.Context, data *identityV1.UserOrgUnit) (err error) {
	var tx *ent.Tx
	tx, err = r.entClient.Client().Tx(ctx)
	if err != nil {
		r.log.Errorf("start transaction failed: %s", err.Error())
		return identityV1.ErrorInternalServerError("start transaction failed")
	}
	defer func() {
		if err != nil {
			if rollbackErr := tx.Rollback(); rollbackErr != nil {
				r.log.Errorf("transaction rollback failed: %s", rollbackErr.Error())
			}
			return
		}
		if commitErr := tx.Commit(); commitErr != nil {
			r.log.Errorf("transaction commit failed: %s", commitErr.Error())
			err = identityV1.ErrorInternalServerError("transaction commit failed")
		}
	}()

	return r.userOrgUnitRepo.AssignUserOrgUnit(ctx, tx, data)
}

// AssignUserOrgUnits assign org units to a user
func (r *userRepo) AssignUserOrgUnits(ctx context.Context, userID uint32, datas []*identityV1.UserOrgUnit) (err error) {
	var tx *ent.Tx
	tx, err = r.entClient.Client().Tx(ctx)
	if err != nil {
		r.log.Errorf("start transaction failed: %s", err.Error())
		return identityV1.ErrorInternalServerError("start transaction failed")
	}
	defer func() {
		if err != nil {
			if rollbackErr := tx.Rollback(); rollbackErr != nil {
				r.log.Errorf("transaction rollback failed: %s", rollbackErr.Error())
			}
			return
		}
		if commitErr := tx.Commit(); commitErr != nil {
			r.log.Errorf("transaction commit failed: %s", commitErr.Error())
			err = identityV1.ErrorInternalServerError("transaction commit failed")
		}
	}()

	return r.userOrgUnitRepo.AssignUserOrgUnits(ctx, tx, userID, datas)
}

// AssignUserPosition assign a position to a user
func (r *userRepo) AssignUserPosition(ctx context.Context, data *identityV1.UserPosition) (err error) {
	var tx *ent.Tx
	tx, err = r.entClient.Client().Tx(ctx)
	if err != nil {
		r.log.Errorf("start transaction failed: %s", err.Error())
		return identityV1.ErrorInternalServerError("start transaction failed")
	}
	defer func() {
		if err != nil {
			if rollbackErr := tx.Rollback(); rollbackErr != nil {
				r.log.Errorf("transaction rollback failed: %s", rollbackErr.Error())
			}
			return
		}
		if commitErr := tx.Commit(); commitErr != nil {
			r.log.Errorf("transaction commit failed: %s", commitErr.Error())
			err = identityV1.ErrorInternalServerError("transaction commit failed")
		}
	}()

	return r.userPositionRepo.AssignUserPosition(ctx, tx, data)
}

// AssignUserPositions assign positions to a user
func (r *userRepo) AssignUserPositions(ctx context.Context, userID uint32, datas []*identityV1.UserPosition) (err error) {
	var tx *ent.Tx
	tx, err = r.entClient.Client().Tx(ctx)
	if err != nil {
		r.log.Errorf("start transaction failed: %s", err.Error())
		return identityV1.ErrorInternalServerError("start transaction failed")
	}
	defer func() {
		if err != nil {
			if rollbackErr := tx.Rollback(); rollbackErr != nil {
				r.log.Errorf("transaction rollback failed: %s", rollbackErr.Error())
			}
			return
		}
		if commitErr := tx.Commit(); commitErr != nil {
			r.log.Errorf("transaction commit failed: %s", commitErr.Error())
			err = identityV1.ErrorInternalServerError("transaction commit failed")
		}
	}()

	return r.userPositionRepo.AssignUserPositions(ctx, tx, userID, datas)
}

// ListUsersByIds get users by ID list
func (r *userRepo) ListUsersByIds(ctx context.Context, ids []uint32) ([]*identityV1.User, error) {
	if len(ids) == 0 {
		return []*identityV1.User{}, nil
	}

	entities, err := r.entClient.Client().User.Query().
		Where(user.IDIn(ids...)).
		All(ctx)
	if err != nil {
		r.log.Errorf("query user by ids failed: %s", err.Error())
		return nil, identityV1.ErrorInternalServerError("query user by ids failed")
	}

	dtos := make([]*identityV1.User, 0, len(entities))
	for _, entity := range entities {
		dto := r.mapper.ToDTO(entity)
		dtos = append(dtos, dto)
	}

	return dtos, nil
}

func (r *userRepo) ListRoleIDsByUserID(ctx context.Context, userID uint32) ([]uint32, error) {
	return r.userRoleRepo.ListRoleIDs(ctx, userID, false)
}

func (r *userRepo) ListPositionIDsByUserID(ctx context.Context, userID uint32) ([]uint32, error) {
	return r.userPositionRepo.ListPositionIDs(ctx, userID, false)
}

func (r *userRepo) ListOrgUnitIDsByUserID(ctx context.Context, userID uint32) ([]uint32, error) {
	return r.userOrgUnitRepo.ListOrgUnitIDs(ctx, userID, false)
}

// ListUserRelationIDs list the role, position, and org unit IDs associated with a user
func (r *userRepo) ListUserRelationIDs(ctx context.Context, userID uint32) (roleIDs []uint32, positionIDs []uint32, orgUnitIDs []uint32, err error) {
	if userID == 0 {
		return
	}

	switch constants.DefaultUserTenantRelationType {
	default:
		fallthrough
	case constants.UserTenantRelationOneToOne:
		return r.listUserRelationIDs(ctx, userID)
	case constants.UserTenantRelationOneToMany:
		return r.membershipRepo.ListMembershipRelationIDs(ctx, userID)
	}
}

// listUserRelationIDsOneToOne list the role, position, and org unit IDs associated with a user (one-to-one relations)
func (r *userRepo) listUserRelationIDs(ctx context.Context, userID uint32) (roleIDs []uint32, positionIDs []uint32, orgUnitIDs []uint32, err error) {
	if userID == 0 {
		r.log.Errorf("invalid user id: %d", userID)
		return
	}

	if roleIDs, err = r.userRoleRepo.ListRoleIDs(ctx, userID, false); err != nil {
		r.log.Errorf("list user role ids failed: %s", err.Error())
		return
	}

	if positionIDs, err = r.userPositionRepo.ListPositionIDs(ctx, userID, false); err != nil {
		r.log.Errorf("list user position ids failed: %s", err.Error())
		return
	}

	if orgUnitIDs, err = r.userOrgUnitRepo.ListOrgUnitIDs(ctx, userID, false); err != nil {
		r.log.Errorf("list user org unit ids failed: %s", err.Error())
		return
	}

	r.log.Debugf("list user relation ids: user_id=%d role_ids=%v position_ids=%v org_unit_ids=%v", userID, roleIDs, positionIDs, orgUnitIDs)

	return
}

func (r *userRepo) ListUserIDsByOrgUnitIDs(ctx context.Context, orgUnitIDs []uint32, excludeExpired bool) ([]uint32, error) {
	return r.userOrgUnitRepo.ListUserIDsByOrgUnitIDs(ctx, orgUnitIDs, excludeExpired)
}

func (r *userRepo) ListUserIDsByPositionIDs(ctx context.Context, positionIDs []uint32, excludeExpired bool) ([]uint32, error) {
	return r.userPositionRepo.ListUserIDsByPositionIDs(ctx, positionIDs, excludeExpired)
}

func (r *userRepo) ListUserIDsByRoleIDs(ctx context.Context, roleIDs []uint32, excludeExpired bool) ([]uint32, error) {
	return r.userRoleRepo.ListUserIDsByRoleIDs(ctx, roleIDs, excludeExpired)
}
