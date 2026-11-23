package data

import (
	"context"
	"strconv"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	"github.com/tx7do/go-utils/copierutil"
	"github.com/tx7do/go-utils/mapper"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	entCrud "github.com/tx7do/go-crud/entgo"
	paginationFilter "github.com/tx7do/go-crud/pagination/filter"

	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/permission"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/predicate"

	permissionV1 "github.com/Mikdad-Force/Ghost/api/gen/go/permission/service/v1"

	"github.com/Mikdad-Force/Ghost/pkg/constants"
	"github.com/Mikdad-Force/Ghost/pkg/utils"
	appViewer "github.com/Mikdad-Force/Ghost/pkg/entgo/viewer"
)

type PermissionRepo struct {
	entClient *entCrud.EntClient[*ent.Client]
	log       *log.Helper

	mapper          *mapper.CopierMapper[permissionV1.Permission, ent.Permission]
	statusConverter *mapper.EnumTypeConverter[permissionV1.Permission_Status, permission.Status]

	repository *entCrud.Repository[
		ent.PermissionQuery, ent.PermissionSelect,
		ent.PermissionCreate, ent.PermissionCreateBulk,
		ent.PermissionUpdate, ent.PermissionUpdateOne,
		ent.PermissionDelete,
		predicate.Permission,
		permissionV1.Permission, ent.Permission,
	]

	permissionApiRepo   *PermissionApiRepo
	permissionMenuRepo  *PermissionMenuRepo
	rolePermissionRepo  *RolePermissionRepo
}

func NewPermissionRepo(
	ctx *bootstrap.Context,
	entClient *entCrud.EntClient[*ent.Client],
	permissionApiRepo *PermissionApiRepo,
	permissionMenuRepo *PermissionMenuRepo,
	rolePermissionRepo *RolePermissionRepo,
) *PermissionRepo {
	repo := &PermissionRepo{
		log:       ctx.NewLoggerHelper("permission/repo/core-service"),
		entClient: entClient,
		mapper: mapper.NewCopierMapper[permissionV1.Permission, ent.Permission](),
		statusConverter: mapper.NewEnumTypeConverter[permissionV1.Permission_Status, permission.Status](
			permissionV1.Permission_Status_name, permissionV1.Permission_Status_value,
		),
		permissionApiRepo:   permissionApiRepo,
		permissionMenuRepo:  permissionMenuRepo,
		rolePermissionRepo:  rolePermissionRepo,
	}

	repo.init()

	return repo
}

func (r *PermissionRepo) init() {
	r.repository = entCrud.NewRepository[
		ent.PermissionQuery, ent.PermissionSelect,
		ent.PermissionCreate, ent.PermissionCreateBulk,
		ent.PermissionUpdate, ent.PermissionUpdateOne,
		ent.PermissionDelete,
		predicate.Permission,
		permissionV1.Permission, ent.Permission,
	](r.mapper)

	r.mapper.AppendConverters(copierutil.NewTimeStringConverterPair())
	r.mapper.AppendConverters(copierutil.NewTimeTimestamppbConverterPair())

	r.mapper.AppendConverters(r.statusConverter.NewConverterPair())
}

func (r *PermissionRepo) Count(ctx context.Context, req *paginationV1.PagingRequest) (*permissionV1.CountPermissionResponse, error) {
	builder := r.entClient.Client().Permission.Query()

	whereSelectors, _, err := r.repository.BuildListSelectorWithPaging(builder, req)
	if len(whereSelectors) != 0 {
		builder.Modify(whereSelectors...)
	}

	count, err := builder.Count(ctx)
	if err != nil {
		r.log.Errorf("query permission count failed: %s", err.Error())
		return nil, permissionV1.ErrorInternalServerError("query permission count failed")
	}

	return &permissionV1.CountPermissionResponse{
		Count: uint64(count),
	}, nil
}

func clearFilterExprByFieldNames(expr *paginationV1.FilterExpr, fieldName string) {
	if expr == nil {
		return
	}

	for i := len(expr.GetConditions()) - 1; i >= 0; i-- {
		cond := expr.GetConditions()[i]
		if cond.GetField() == fieldName {
			expr.Conditions = append(expr.Conditions[:i], expr.Conditions[i+1:]...)
		}
	}

	for _, subExpr := range expr.GetGroups() {
		clearFilterExprByFieldNames(subExpr, fieldName)
	}
}

func (r *PermissionRepo) List(ctx context.Context, req *paginationV1.PagingRequest, limitPermissionIDs []uint32) (*permissionV1.ListPermissionResponse, error) {
	if req == nil {
		return nil, permissionV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().Permission.Query()

	if len(limitPermissionIDs) > 0 {
		filterExpr, err := paginationFilter.ConvertFilterByPagingRequest(req)
		if err != nil {
			return nil, err
		}
		if filterExpr != nil {
			clearFilterExprByFieldNames(filterExpr, "id")
			req.FilteringType = &paginationV1.PagingRequest_FilterExpr{FilterExpr: filterExpr}
		}

		var strIDs []string
		for _, id := range limitPermissionIDs {
			strIDs = append(strIDs, strconv.FormatUint(uint64(id), 10))
		}

		condition := &paginationV1.FilterCondition{
			Field:  "id",
			Op:     paginationV1.Operator_IN,
			Values: strIDs,
		}

		if req.FilteringType == nil {
			req.FilteringType = &paginationV1.PagingRequest_FilterExpr{
				FilterExpr: &paginationV1.FilterExpr{
					Type: paginationV1.ExprType_AND,
					Conditions: []*paginationV1.FilterCondition{
						condition,
					},
				},
			}
		} else {
			req.GetFilterExpr().Conditions = append(req.GetFilterExpr().GetConditions(), condition)
		}
	}

	ret, err := r.repository.ListWithPaging(ctx, builder, builder.Clone(), req)
	if err != nil {
		return nil, err
	}
	if ret == nil {
		return &permissionV1.ListPermissionResponse{Total: 0, Items: nil}, nil
	}

	hasMenuID := hasPath("menu_id", req.GetFieldMask())
	hasApiID := hasPath("api_id", req.GetFieldMask())

	for _, dto := range ret.Items {
		if hasMenuID {
			menuIDs, err := r.permissionMenuRepo.ListMenuIDs(ctx, []uint32{dto.GetId()})
			if err != nil {
				return nil, err
			}
			dto.MenuIds = menuIDs
		}
		if hasApiID {
			apiIDs, err := r.permissionApiRepo.ListApiIDs(ctx, []uint32{dto.GetId()})
			if err != nil {
				return nil, err
			}
			dto.ApiIds = apiIDs
		}
	}

	return &permissionV1.ListPermissionResponse{
		Total: ret.Total,
		Items: ret.Items,
	}, nil
}

// GetPermissionCodesByIDs Get permission codes by permission ID list
// Permission definitions are a platform-level global catalog (tenant_id=0); queries in a tenant context must switch to the system view,
// otherwise TenantPrivacy injects a tenant_id filter and no permission codes are found.
func (r *PermissionRepo) GetPermissionCodesByIDs(ctx context.Context, ids []uint32) ([]string, error) {
	ctx = appViewer.NewSystemViewerContext(ctx)
	q := r.entClient.Client().Permission.Query().
		Where(
			permission.IDIn(ids...),
		)

	codes, err := q.
		Select(permission.FieldCode).
		Strings(ctx)
	if err != nil {
		r.log.Errorf("query permission codes by ids failed: %s", err.Error())
		return nil, permissionV1.ErrorInternalServerError("query permission codes by ids failed")
	}
	return codes, nil
}

// GetPermissionIDsByCodes Get permission IDs by permission code list
// Permission definitions are a platform-level global catalog and must be queried via the system view (see the GetPermissionCodesByIDs comment).
func (r *PermissionRepo) GetPermissionIDsByCodes(ctx context.Context, codes []string) ([]uint32, error) {
	ctx = appViewer.NewSystemViewerContext(ctx)
	q := r.entClient.Client().Permission.Query().
		Where(
			permission.CodeIn(codes...),
		)

	intIDs, err := q.
		Select(permission.FieldID).
		Ints(ctx)
	if err != nil {
		r.log.Errorf("query permission ids by codes failed: %s", err.Error())
		return nil, permissionV1.ErrorInternalServerError("query permission ids by codes failed")
	}
	ids := make([]uint32, len(intIDs))
	for i, v := range intIDs {
		ids[i] = uint32(v)
	}
	return ids, nil
}

// GetPermissionIDsByCodesWithTx Get permission IDs by permission code list
func (r *PermissionRepo) GetPermissionIDsByCodesWithTx(ctx context.Context, tx *ent.Tx, codes []string) ([]uint32, error) {
	q := tx.Permission.Query().
		Where(
			permission.CodeIn(codes...),
		)

	intIDs, err := q.
		Select(permission.FieldID).
		Ints(ctx)
	if err != nil {
		r.log.Errorf("query permission ids by codes failed: %s", err.Error())
		return nil, permissionV1.ErrorInternalServerError("query permission ids by codes failed")
	}
	ids := make([]uint32, len(intIDs))
	for i, v := range intIDs {
		ids[i] = uint32(v)
	}
	return ids, nil
}

// IsExist Check whether a Permission exists
func (r *PermissionRepo) IsExist(ctx context.Context, id uint32) (bool, error) {
	exist, err := r.entClient.Client().Permission.Query().
		Where(permission.IDEQ(id)).
		Exist(ctx)
	if err != nil {
		r.log.Errorf("query exist failed: %s", err.Error())
		return false, permissionV1.ErrorInternalServerError("query exist failed")
	}
	return exist, nil
}

// Get Get a Permission
func (r *PermissionRepo) Get(ctx context.Context, req *permissionV1.GetPermissionRequest) (*permissionV1.Permission, error) {
	if req == nil {
		return nil, permissionV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().Permission.Query()

	var whereCond []func(s *sql.Selector)
	switch req.QueryBy.(type) {
	default:
	case *permissionV1.GetPermissionRequest_Id:
		whereCond = append(whereCond, permission.IDEQ(req.GetId()))
	case *permissionV1.GetPermissionRequest_Code:
		whereCond = append(whereCond, permission.CodeEQ(req.GetCode()))
	}

	dto, err := r.repository.Get(ctx, builder, req.GetViewMask(), whereCond...)
	if err != nil {
		return nil, err
	}

	if hasPath("api_id", req.GetViewMask()) {
		apiIDs, err := r.permissionApiRepo.ListApiIDs(ctx, []uint32{dto.GetId()})
		if err != nil {
			return nil, err
		}
		dto.ApiIds = apiIDs
	}
	if hasPath("menu_id", req.GetViewMask()) {
		menuIDs, err := r.permissionMenuRepo.ListMenuIDs(ctx, []uint32{dto.GetId()})
		if err != nil {
			return nil, err
		}
		dto.MenuIds = menuIDs
	}

	return dto, err
}

func hasPath(path string, fieldMask *fieldmaskpb.FieldMask) bool {
	if fieldMask == nil {
		return true
	}
	for _, p := range fieldMask.GetPaths() {
		if path == p {
			return true
		}
	}
	return false
}

// Create Create a Permission
func (r *PermissionRepo) Create(ctx context.Context, req *permissionV1.CreatePermissionRequest) error {
	if req == nil || req.Data == nil {
		return permissionV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.newPermissionCreate(req.Data)

	var entity *ent.Permission
	var err error
	if entity, err = builder.Save(ctx); err != nil {
		r.log.Errorf("insert permission failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("insert permission failed")
	}

	if len(req.Data.ApiIds) > 0 {
		if err = r.permissionApiRepo.AssignApis(ctx, entity.ID, req.Data.GetApiIds()); err != nil {
			return err
		}
	}
	if len(req.Data.MenuIds) > 0 {
		if err = r.permissionMenuRepo.AssignMenus(ctx, entity.ID, req.Data.GetMenuIds()); err != nil {
			return err
		}
	}

	return nil
}

// BatchCreate Batch-create Permissions
func (r *PermissionRepo) BatchCreate(ctx context.Context, permissions []*permissionV1.Permission) (err error) {
	if len(permissions) == 0 {
		return permissionV1.ErrorBadRequest("invalid parameter")
	}

	var permissionCreates []*ent.PermissionCreate
	for _, perm := range permissions {
		pc := r.newPermissionCreate(perm)
		permissionCreates = append(permissionCreates, pc)
	}

	builder := r.entClient.Client().Permission.CreateBulk(permissionCreates...)

	var entities []*ent.Permission
	if entities, err = builder.Save(ctx); err != nil {
		r.log.Errorf("batch insert permissions failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("batch insert permissions failed")
	}

	for i, perm := range permissions {
		entity := entities[i]

		if err = r.permissionApiRepo.AssignApis(ctx, entity.ID, perm.GetApiIds()); err != nil {
			return err
		}

		if err = r.permissionMenuRepo.AssignMenus(ctx, entity.ID, perm.GetMenuIds()); err != nil {
			return err
		}
	}

	return nil
}

// newPermissionCreate Create a Permission Create builder
func (r *PermissionRepo) newPermissionCreate(permission *permissionV1.Permission) *ent.PermissionCreate {
	builder := r.entClient.Client().Permission.Create().
		SetName(permission.GetName()).
		SetCode(permission.GetCode()).
		SetNillableStatus(r.statusConverter.ToEntity(permission.Status)).
		SetNillableDescription(permission.Description).
		SetNillableGroupID(permission.GroupId).
		SetNillableCreatedBy(permission.CreatedBy).
		SetCreatedAt(time.Now())

	if permission.Id != nil {
		builder.SetID(permission.GetId())
	}

	return builder
}

// Update Update a Permission
func (r *PermissionRepo) Update(ctx context.Context, req *permissionV1.UpdatePermissionRequest) error {
	if req == nil || req.Data == nil {
		return permissionV1.ErrorBadRequest("invalid parameter")
	}

	// Create if not exists
	if req.GetAllowMissing() {
		exist, err := r.IsExist(ctx, req.GetId())
		if err != nil {
			return err
		}
		if !exist {
			createReq := &permissionV1.CreatePermissionRequest{Data: req.Data}
			createReq.Data.CreatedBy = createReq.Data.UpdatedBy
			createReq.Data.UpdatedBy = nil
			return r.Create(ctx, createReq)
		}
	}

	// Exclude relation fields: api_ids / menu_ids belong to relation tables, not columns of sys_permissions.
	// If left in updateMask, an empty value is treated as a nil field and generates `SET api_ids=NULL` SQL, causing a column-not-found error.
	// Relations are maintained separately by AssignApis / AssignMenus below.
	if req.UpdateMask != nil {
		req.UpdateMask.Paths = utils.FilterBlacklist(req.UpdateMask.GetPaths(), []string{
			"api_ids", "menu_ids",
		})
	}

	builder := r.entClient.Client().Debug().Permission.UpdateOneID(req.GetId())
	// Tenant scope: only update the current tenant's permissions to avoid modifying other tenants' data (added via the hasTenant condition)
	if tid, hasTenant := maybeTenantFromViewer(ctx); hasTenant {
		builder.Where(permission.TenantIDEQ(tid))
	}
	callerUserID, hasUser := viewerUserIDFromContext(ctx)
	perm, err := r.repository.UpdateOne(ctx, builder, req.Data, req.GetUpdateMask(),
		func(dto *permissionV1.Permission) {
			builder.
				SetNillableName(req.Data.Name).
				SetNillableCode(req.Data.Code).
				SetNillableGroupID(req.Data.GroupId).
				SetNillableStatus(r.statusConverter.ToEntity(req.Data.Status)).
				SetNillableDescription(req.Data.Description).
				SetUpdatedAt(time.Now())

			// updated_by is forced to the caller's identity to ensure truthful audit attribution; ignore the client value
			if hasUser {
				builder.SetUpdatedBy(callerUserID)
			}
		},
		func(s *sql.Selector) {
			s.Where(sql.EQ(permission.FieldID, req.GetId()))
		},
	)
	if err != nil {
		return err
	}

	if err = r.permissionApiRepo.AssignApis(ctx, perm.GetId(), req.Data.GetApiIds()); err != nil {
		return err
	}

	if err = r.permissionMenuRepo.AssignMenus(ctx, perm.GetId(), req.Data.GetMenuIds()); err != nil {
		return err
	}

	return nil
}

// Delete Delete a Permission
func (r *PermissionRepo) Delete(ctx context.Context, req *permissionV1.DeletePermissionRequest) (err error) {
	if req == nil {
		return permissionV1.ErrorBadRequest("invalid parameter")
	}

	// First resolve the affected permission IDs (for cascading cleanup), using a non-transactional read during resolution
	var permissionIDs []uint32
	switch req.QueryBy.(type) {
	default:
	case *permissionV1.DeletePermissionRequest_Id:
		permissionIDs = append(permissionIDs, req.GetId())

	case *permissionV1.DeletePermissionRequest_Code:
		codeQuery := r.entClient.Client().Permission.Query().Where(permission.CodeEQ(req.GetCode()))
		// Tenant scope: only resolve the current tenant's permissions to avoid cascading deletion of other tenants' relations by code (added via the hasTenant condition)
		if tid, hasTenant := maybeTenantFromViewer(ctx); hasTenant {
			codeQuery.Where(permission.TenantIDEQ(tid))
		}
		permissionIDs, err = codeQuery.IDs(ctx)
		if err != nil {
			r.log.Errorf("get permission ids by code failed: %s", err.Error())
			return permissionV1.ErrorInternalServerError("get permission ids by code failed")
		}

	case *permissionV1.DeletePermissionRequest_GroupId:
		groupQuery := r.entClient.Client().Permission.Query().Where(permission.GroupIDEQ(req.GetGroupId()))
		// Tenant scope: only resolve the current tenant's permissions to avoid cascading deletion of other tenants' relations by group (added via the hasTenant condition)
		if tid, hasTenant := maybeTenantFromViewer(ctx); hasTenant {
			groupQuery.Where(permission.TenantIDEQ(tid))
		}
		permissionIDs, err = groupQuery.IDs(ctx)
		if err != nil {
			r.log.Errorf("get permission ids by group id failed: %s", err.Error())
			return permissionV1.ErrorInternalServerError("get permission ids by group id failed")
		}
	}

	// The main delete and cascading cleanup must be in the same transaction to avoid dangling relations on partial failure
	var tx *ent.Tx
	tx, err = r.entClient.Client().Tx(ctx)
	if err != nil {
		r.log.Errorf("start transaction failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("start transaction failed")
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
			err = permissionV1.ErrorInternalServerError("transaction commit failed")
		}
	}()

	// Main delete: choose the predicate via QueryBy, all executed within the same transaction
	var primaryBuilder *ent.PermissionDelete
	switch req.QueryBy.(type) {
	default:
	case *permissionV1.DeletePermissionRequest_Id:
		primaryBuilder = tx.Permission.Delete().Where(permission.IDEQ(req.GetId()))
	case *permissionV1.DeletePermissionRequest_Code:
		primaryBuilder = tx.Permission.Delete().Where(permission.CodeEQ(req.GetCode()))
	case *permissionV1.DeletePermissionRequest_GroupId:
		primaryBuilder = tx.Permission.Delete().Where(permission.GroupIDEQ(req.GetGroupId()))
	}
	// Tenant scope: only delete the current tenant's permissions to avoid deleting other tenants' data (added via the hasTenant condition)
	if tid, hasTenant := maybeTenantFromViewer(ctx); hasTenant {
		primaryBuilder.Where(permission.TenantIDEQ(tid))
	}
	if _, err = primaryBuilder.Exec(ctx); err != nil {
		r.log.Errorf("delete permission failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("delete permission failed")
	}

	// Cascading cleanup: permission_api / permission_menu / role_permission
	// These relation tables must commit/roll back together with the main delete, otherwise dangling rows pointing to deleted permissions remain
	if err = r.permissionApiRepo.CleanByPermissionIDs(ctx, tx, permissionIDs); err != nil {
		r.log.Errorf("clean permission apis failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("clean permission apis failed")
	}

	if err = r.permissionMenuRepo.CleanByPermissionIDs(ctx, tx, permissionIDs); err != nil {
		r.log.Errorf("clean permission menus failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("clean permission menus failed")
	}

	if err = r.rolePermissionRepo.CleanByPermissionIDs(ctx, tx, permissionIDs); err != nil {
		r.log.Errorf("clean role permissions failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("clean role permissions failed")
	}

	return nil
}

// Truncate Clear table data
func (r *PermissionRepo) Truncate(ctx context.Context) error {
	if _, err := r.entClient.Client().Permission.Delete().Exec(ctx); err != nil {
		r.log.Errorf("failed to truncate permission table: %s", err.Error())
		return permissionV1.ErrorInternalServerError("truncate failed")
	}

	if err := r.permissionApiRepo.Truncate(ctx); err != nil {
		return err
	}

	if err := r.permissionMenuRepo.Truncate(ctx); err != nil {
		return err
	}

	return nil
}

// CleanPermissionsByCodes Clear permissions with the given permission codes
func (r *PermissionRepo) CleanPermissionsByCodes(ctx context.Context, codes []string) error {
	builder := r.entClient.Client().Permission.Delete().
		Where(
			permission.CodeIn(codes...),
		)

	_, err := builder.Exec(ctx)
	if err != nil {
		r.log.Errorf("delete permissions by codes failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("delete permissions by codes failed")
	}

	return nil
}

// CleanApiPermissions Clear API-related permissions
func (r *PermissionRepo) CleanApiPermissions(ctx context.Context) error {
	return r.permissionApiRepo.Truncate(ctx)
}

// CleanDataPermissions Clear data permissions
func (r *PermissionRepo) CleanDataPermissions(ctx context.Context) error {
	return nil
}

// CleanMenuPermissions Clear menu-related permissions
func (r *PermissionRepo) CleanMenuPermissions(ctx context.Context) error {
	return r.permissionMenuRepo.Truncate(ctx)
}

// TruncateBizPermissions Clear business permissions
func (r *PermissionRepo) TruncateBizPermissions(ctx context.Context) error {
	builder := r.entClient.Client().Permission.Delete().
		Where(
			permission.Not(permission.CodeHasPrefix(constants.SystemPermissionCodePrefix)),
		)

	_, err := builder.Exec(ctx)
	if err != nil {
		r.log.Errorf("truncate biz permissions failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("truncate biz permissions failed")
	}

	_ = r.CleanApiPermissions(ctx)
	_ = r.CleanMenuPermissions(ctx)

	return nil
}

// ListPermissionIdsByCodes Get permission IDs by permission code list
// Permission definitions are a platform-level global catalog and must be queried via the system view (see the GetPermissionCodesByIDs comment).
func (r *PermissionRepo) ListPermissionIdsByCodes(ctx context.Context, codes []string) ([]uint32, error) {
	ctx = appViewer.NewSystemViewerContext(ctx)
	q := r.entClient.Client().Permission.Query().
		Where(
			permission.CodeIn(codes...),
		)

	intIDs, err := q.
		Select(permission.FieldID).
		Ints(ctx)
	if err != nil {
		r.log.Errorf("query permission ids by codes failed: %s", err.Error())
		return nil, permissionV1.ErrorInternalServerError("query permission ids by codes failed")
	}
	ids := make([]uint32, len(intIDs))
	for i, v := range intIDs {
		ids[i] = uint32(v)
	}
	return ids, nil
}

// ListPermissionCodesByIds Get permission codes by permission ID list
// Permission definitions are a platform-level global catalog and must be queried via the system view (see the GetPermissionCodesByIDs comment).
func (r *PermissionRepo) ListPermissionCodesByIds(ctx context.Context, ids []uint32) ([]string, error) {
	ctx = appViewer.NewSystemViewerContext(ctx)
	q := r.entClient.Client().Permission.Query().
		Where(
			permission.IDIn(ids...),
		)

	codes, err := q.
		Select(permission.FieldCode).
		Strings(ctx)
	if err != nil {
		r.log.Errorf("query permission codes by ids failed: %s", err.Error())
		return nil, permissionV1.ErrorInternalServerError("query permission codes by ids failed")
	}
	return codes, nil
}

// ListApiIDsByPermissionIDs List the API resource IDs associated with permissions
func (r *PermissionRepo) ListApiIDsByPermissionIDs(ctx context.Context, permissionIDs []uint32) ([]uint32, error) {
	apiIDs, err := r.permissionApiRepo.ListApiIDs(ctx, permissionIDs)
	if err != nil {
		return nil, err
	}

	return apiIDs, nil
}

func (r *PermissionRepo) ListApiIDsByPermissionCodes(ctx context.Context, permissionCodes []string) ([]uint32, error) {
	permissionIDs, err := r.ListPermissionIdsByCodes(ctx, permissionCodes)
	if err != nil {
		return nil, err
	}

	apiIDs, err := r.permissionApiRepo.ListApiIDs(ctx, permissionIDs)
	if err != nil {
		return nil, err
	}

	return apiIDs, nil
}

// ListMenuIDsByPermissionIDs List the menu IDs associated with permissions
func (r *PermissionRepo) ListMenuIDsByPermissionIDs(ctx context.Context, permissionIDs []uint32) ([]uint32, error) {
	apiIDs, err := r.permissionMenuRepo.ListMenuIDs(ctx, permissionIDs)
	if err != nil {
		return nil, err
	}

	return apiIDs, nil
}

func (r *PermissionRepo) ListMenuIDsByPermissionCodes(ctx context.Context, permissionCodes []string) ([]uint32, error) {
	permissionIDs, err := r.ListPermissionIdsByCodes(ctx, permissionCodes)
	if err != nil {
		return nil, err
	}

	apiIDs, err := r.permissionMenuRepo.ListMenuIDs(ctx, permissionIDs)
	if err != nil {
		return nil, err
	}

	return apiIDs, nil
}

func (r *PermissionRepo) ListPermissionResources(ctx context.Context, req *permissionV1.ListPermissionResourcesRequest) (*permissionV1.ListPermissionResourcesResponse, error) {
	if len(req.GetPermissionIds()) == 0 {
		return nil, permissionV1.ErrorBadRequest("invalid parameter")
	}

	resp := &permissionV1.ListPermissionResourcesResponse{
		Resources: make(map[int32]*permissionV1.PermissionResourceIds),
	}

	for _, pid := range req.GetResourceTypes() {
		switch pid {
		case permissionV1.ListPermissionResourcesRequest_API:
			apiIDs, err := r.permissionApiRepo.ListApiIDs(ctx, req.GetPermissionIds())
			if err != nil {
				return nil, err
			}
			resp.Resources[int32(permissionV1.ListPermissionResourcesRequest_API)] = &permissionV1.PermissionResourceIds{
				Ids: apiIDs,
			}

		case permissionV1.ListPermissionResourcesRequest_MENU:
			menuIDs, err := r.permissionMenuRepo.ListMenuIDs(ctx, req.GetPermissionIds())
			if err != nil {
				return nil, err
			}
			resp.Resources[int32(permissionV1.ListPermissionResourcesRequest_MENU)] = &permissionV1.PermissionResourceIds{
				Ids: menuIDs,
			}

		default:
			continue
		}
	}

	return resp, nil
}
