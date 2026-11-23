package data

import (
	"context"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	entCrud "github.com/tx7do/go-crud/entgo"

	"github.com/tx7do/go-utils/copierutil"
	"github.com/tx7do/go-utils/mapper"
	"github.com/tx7do/go-utils/trans"

	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/predicate"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/role"

	permissionV1 "github.com/Mikdad-Force/Ghost/api/gen/go/permission/service/v1"

	"github.com/Mikdad-Force/Ghost/pkg/constants"
	"github.com/Mikdad-Force/Ghost/pkg/utils"
)

type RoleRepo struct {
	entClient *entCrud.EntClient[*ent.Client]
	log       *log.Helper

	mapper          *mapper.CopierMapper[permissionV1.Role, ent.Role]
	statusConverter *mapper.EnumTypeConverter[permissionV1.Role_Status, role.Status]
	typeConverter   *mapper.EnumTypeConverter[permissionV1.Role_Type, role.Type]

	repository *entCrud.Repository[
		ent.RoleQuery, ent.RoleSelect,
		ent.RoleCreate, ent.RoleCreateBulk,
		ent.RoleUpdate, ent.RoleUpdateOne,
		ent.RoleDelete,
		predicate.Role,
		permissionV1.Role, ent.Role,
	]

	rolePermissionRepo *RolePermissionRepo
	permissionRepo     *PermissionRepo
	roleMetadataRepo   *RoleMetadataRepo
	userRoleRepo       *UserRoleRepo
}

func NewRoleRepo(
	ctx *bootstrap.Context,
	entClient *entCrud.EntClient[*ent.Client],
	rolePermissionRepo *RolePermissionRepo,
	permissionRepo *PermissionRepo,
	roleMetadataRepo *RoleMetadataRepo,
	userRoleRepo *UserRoleRepo,
) *RoleRepo {
	repo := &RoleRepo{
		log:       ctx.NewLoggerHelper("role/repo/core-service"),
		entClient: entClient,
		mapper:    mapper.NewCopierMapper[permissionV1.Role, ent.Role](),
		statusConverter: mapper.NewEnumTypeConverter[permissionV1.Role_Status, role.Status](
			permissionV1.Role_Status_name,
			permissionV1.Role_Status_value,
		),
		typeConverter: mapper.NewEnumTypeConverter[permissionV1.Role_Type, role.Type](
			permissionV1.Role_Type_name,
			permissionV1.Role_Type_value,
		),
		permissionRepo:     permissionRepo,
		rolePermissionRepo: rolePermissionRepo,
		roleMetadataRepo:   roleMetadataRepo,
		userRoleRepo:       userRoleRepo,
	}

	repo.init()

	return repo
}

func (r *RoleRepo) init() {
	r.repository = entCrud.NewRepository[
		ent.RoleQuery, ent.RoleSelect,
		ent.RoleCreate, ent.RoleCreateBulk,
		ent.RoleUpdate, ent.RoleUpdateOne,
		ent.RoleDelete,
		predicate.Role,
		permissionV1.Role, ent.Role,
	](r.mapper)

	r.mapper.AppendConverters(copierutil.NewTimeStringConverterPair())
	r.mapper.AppendConverters(copierutil.NewTimeTimestamppbConverterPair())

	r.mapper.AppendConverters(r.statusConverter.NewConverterPair())
	r.mapper.AppendConverters(r.typeConverter.NewConverterPair())
}

// Count Count the number of roles
func (r *RoleRepo) count(ctx context.Context, whereCond []func(s *sql.Selector)) (int, error) {
	builder := r.entClient.Client().Role.Query()
	if len(whereCond) != 0 {
		builder.Modify(whereCond...)
	}

	count, err := builder.Count(ctx)
	if err != nil {
		r.log.Errorf("query count failed: %s", err.Error())
		return 0, permissionV1.ErrorInternalServerError("query count failed")
	}

	return count, nil
}

func (r *RoleRepo) Count(ctx context.Context, req *paginationV1.PagingRequest) (int, error) {
	builder := r.entClient.Client().Role.Query()

	whereSelectors, _, err := r.repository.BuildListSelectorWithPaging(builder, req)
	if len(whereSelectors) != 0 {
		builder.Modify(whereSelectors...)
	}

	count, err := builder.Count(ctx)
	if err != nil {
		r.log.Errorf("query role count failed: %s", err.Error())
		return 0, permissionV1.ErrorInternalServerError("query count failed")
	}

	return count, nil
}

// IsExist Check whether a role exists
func (r *RoleRepo) IsExist(ctx context.Context, id uint32) (bool, error) {
	exist, err := r.entClient.Client().Role.Query().
		Where(role.IDEQ(id)).
		Exist(ctx)
	if err != nil {
		r.log.Errorf("query exist failed: %s", err.Error())
		return false, permissionV1.ErrorInternalServerError("query exist failed")
	}
	return exist, nil
}

// List List role information
func (r *RoleRepo) List(ctx context.Context, req *paginationV1.PagingRequest) (*permissionV1.ListRoleResponse, error) {
	if req == nil {
		return nil, permissionV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().Role.Query()

	ret, err := r.repository.ListWithPaging(ctx, builder, builder.Clone(), req)
	if err != nil {
		return nil, err
	}
	if ret == nil {
		return &permissionV1.ListRoleResponse{Total: 0, Items: nil}, nil
	}

	for _, item := range ret.Items {
		_ = r.fillPermissionIDs(ctx, item)
	}

	return &permissionV1.ListRoleResponse{
		Total: ret.Total,
		Items: ret.Items,
	}, nil
}

// fillPermissionIDs Fill in the role's permission ID list
func (r *RoleRepo) fillPermissionIDs(ctx context.Context, dto *permissionV1.Role) error {
	permissionIDs, err := r.rolePermissionRepo.ListPermissionIDs(ctx, dto.GetId())
	if err != nil {
		r.log.Errorf("list permission ids failed: %s", err.Error())
		return err
	}
	dto.Permissions = permissionIDs
	return nil
}

// ListRoleCodesByIds Get role codes by role ID list
func (r *RoleRepo) ListRoleCodesByIds(ctx context.Context, roleIDs []uint32) ([]string, error) {
	if len(roleIDs) == 0 {
		return []string{}, nil
	}

	entities, err := r.entClient.Client().Role.Query().
		Where(role.IDIn(roleIDs...)).
		All(ctx)
	if err != nil {
		r.log.Errorf("query role codes failed: %s", err.Error())
		return nil, permissionV1.ErrorInternalServerError("query role codes failed")
	}

	codes := make([]string, 0, len(entities))
	for _, entity := range entities {
		if entity.Code != nil {
			codes = append(codes, *entity.Code)
		}
	}

	return codes, nil
}

// ListRolesByRoleCodes Get roles by role code list
func (r *RoleRepo) ListRolesByRoleCodes(ctx context.Context, codes []string) ([]*permissionV1.Role, error) {
	if len(codes) == 0 {
		return []*permissionV1.Role{}, nil
	}

	// role.code is unique only per (tenant_id, code). Querying by a code list in a platform context (tid=0)
	// returns all matching roles across tenants, leaking roles/permissions across tenants. Only allow queries within a named tenant context (tid>0).
	if _, hasTenant := maybeTenantFromViewer(ctx); !hasTenant {
		return nil, permissionV1.ErrorBadRequest("tenant scope required to query roles by codes")
	}

	entities, err := r.entClient.Client().Role.Query().
		Where(role.CodeIn(codes...)).
		All(ctx)
	if err != nil {
		r.log.Errorf("query roles by codes failed: %s", err.Error())
		return nil, permissionV1.ErrorInternalServerError("query roles by codes failed")
	}

	dtos := make([]*permissionV1.Role, 0, len(entities))
	for _, entity := range entities {
		dto := r.mapper.ToDTO(entity)
		dtos = append(dtos, dto)
	}

	for _, item := range dtos {
		_ = r.fillPermissionIDs(ctx, item)
	}

	return dtos, nil
}

// ListRolesByRoleIds Get roles by role ID list
func (r *RoleRepo) ListRolesByRoleIds(ctx context.Context, ids []uint32) ([]*permissionV1.Role, error) {
	if len(ids) == 0 {
		return []*permissionV1.Role{}, nil
	}

	entities, err := r.entClient.Client().Role.Query().
		Where(role.IDIn(ids...)).
		All(ctx)
	if err != nil {
		r.log.Errorf("query roles by ids failed: %s", err.Error())
		return nil, permissionV1.ErrorInternalServerError("query roles by ids failed")
	}

	dtos := make([]*permissionV1.Role, 0, len(entities))
	for _, entity := range entities {
		dto := r.mapper.ToDTO(entity)
		dtos = append(dtos, dto)
	}

	for _, item := range dtos {
		_ = r.fillPermissionIDs(ctx, item)
	}

	return dtos, nil
}

// ListRoleCodesByRoleIds Get role codes by role ID list
func (r *RoleRepo) ListRoleCodesByRoleIds(ctx context.Context, ids []uint32) ([]string, error) {
	if len(ids) == 0 {
		return []string{}, nil
	}

	entities, err := r.entClient.Client().Role.Query().
		Where(role.IDIn(ids...)).
		All(ctx)
	if err != nil {
		r.log.Errorf("query role codes failed: %s", err.Error())
		return nil, permissionV1.ErrorInternalServerError("query role codes failed")
	}

	codes := make([]string, 0, len(entities))
	for _, entity := range entities {
		if entity.Code != nil {
			codes = append(codes, *entity.Code)
		}
	}

	return codes, nil
}

// ListRoleIDsByRoleCodes Get role IDs by role code list
func (r *RoleRepo) ListRoleIDsByRoleCodes(ctx context.Context, codes []string) ([]uint32, error) {
	if len(codes) == 0 {
		return []uint32{}, nil
	}

	// role.code is unique only per (tenant_id, code). Querying by a code list in a platform context (tid=0)
	// returns all matching role IDs across tenants, leaking roles/permissions across tenants. Only allow queries within a named tenant context (tid>0).
	if _, hasTenant := maybeTenantFromViewer(ctx); !hasTenant {
		return nil, permissionV1.ErrorBadRequest("tenant scope required to query role ids by codes")
	}

	entities, err := r.entClient.Client().Role.Query().
		Where(role.CodeIn(codes...)).
		Select(role.FieldID).
		All(ctx)
	if err != nil {
		r.log.Errorf("query role ids failed: %s", err.Error())
		return nil, permissionV1.ErrorInternalServerError("query role ids failed")
	}

	ids := make([]uint32, 0, len(entities))
	for _, entity := range entities {
		ids = append(ids, entity.ID)
	}

	return ids, nil
}

// Get Get role information
func (r *RoleRepo) Get(ctx context.Context, req *permissionV1.GetRoleRequest) (*permissionV1.Role, error) {
	if req == nil {
		return nil, permissionV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().Role.Query()

	var whereCond []func(s *sql.Selector)
	switch req.QueryBy.(type) {
	default:
	case *permissionV1.GetRoleRequest_Id:
		whereCond = append(whereCond, role.IDEQ(req.GetId()))
	case *permissionV1.GetRoleRequest_Name:
		// role.name is not unique even within a tenant; querying by name in a platform context (tid=0) always matches rows across tenants,
		// causing .Only() to report `not singular`. Only allow querying by name within a named tenant context (tid>0).
		if _, hasTenant := maybeTenantFromViewer(ctx); !hasTenant {
			return nil, permissionV1.ErrorBadRequest("tenant scope required to query role by name")
		}
		whereCond = append(whereCond, role.NameEQ(req.GetName()))
	case *permissionV1.GetRoleRequest_Code:
		// role.code is unique only per (tenant_id, code). Querying by code in a platform context (tid=0)
		// would match rows across tenants, causing .Only() to report `not singular`. Use GetTemplateRole for template role queries.
		// Only allow querying by code within a named tenant context (tid>0).
		if _, hasTenant := maybeTenantFromViewer(ctx); !hasTenant {
			return nil, permissionV1.ErrorBadRequest("tenant scope required to query role by code")
		}
		whereCond = append(whereCond, role.CodeEQ(req.GetCode()))
	}

	dto, err := r.repository.Get(ctx, builder, req.GetViewMask(), whereCond...)
	if err != nil {
		return nil, err
	}

	_ = r.fillPermissionIDs(ctx, dto)

	return dto, err
}

// GetTenantRoleByCode Find a role by code within the given tenant.
// Uses an explicit tenantID instead of the viewer context, for finding a new user's default role in their tenant during registration.
func (r *RoleRepo) GetTenantRoleByCode(ctx context.Context, tenantID uint32, code string) (*permissionV1.Role, error) {
	if tenantID == 0 || code == "" {
		return nil, permissionV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().Role.Query().
		Where(
			role.TenantIDEQ(tenantID),
			role.CodeEQ(code),
			role.StatusEQ(role.StatusOn),
		)

	ret, err := r.repository.Get(ctx, builder, nil)
	if err != nil {
		return nil, err
	}

	_ = r.fillPermissionIDs(ctx, ret)

	return ret, err
}

// GetTemplateRole Get template role information
func (r *RoleRepo) GetTemplateRole(ctx context.Context, templateCode string) (*permissionV1.Role, error) {
	if templateCode == "" {
		return nil, permissionV1.ErrorBadRequest("invalid parameter")
	}

	code := constants.TemplateRoleCodePrefix + templateCode
	builder := r.entClient.Client().Role.Query().
		Where(
			role.CodeEQ(code),
			role.StatusEQ(role.StatusOn),
			role.IsProtectedEQ(true),
			role.Or(
				role.TenantIDIsNil(),
				role.TenantIDEQ(0),
			),
		)

	dto, err := r.repository.Get(ctx, builder, nil)
	if err != nil {
		return nil, err
	}

	_ = r.fillPermissionIDs(ctx, dto)

	return dto, err
}

// CreateTenantRoleFromTemplate Create a tenant role from a template
func (r *RoleRepo) CreateTenantRoleFromTemplate(ctx context.Context, tx *ent.Tx, tenantID, operatorID uint32) (dto *permissionV1.Role, err error) {
	// Query the template role (a protected template with tenant_id=0) through the dedicated GetTemplateRole,
	// which already includes TenantIDIsNil/TenantIDEQ(0) filters, avoiding the generic Get(Code) in a platform context
	// matching rows across tenants or hitting a non-template role.
	roleTemplate, err := r.GetTemplateRole(ctx, constants.TenantAdminRoleCode)
	if err != nil {
		return nil, err
	}

	roleTemplate.Id = nil
	roleTemplate.Name = trans.Ptr(constants.DefaultTenantManagerRoleName)
	roleTemplate.Code = trans.Ptr(constants.ExtractRoleCodeFromTemplate(roleTemplate.GetCode()))
	roleTemplate.Type = trans.Ptr(permissionV1.Role_TENANT)
	roleTemplate.IsProtected = trans.Ptr(true)
	roleTemplate.TenantId = trans.Ptr(tenantID)
	roleTemplate.CreatedBy = trans.Ptr(operatorID)
	roleTemplate.CreatedAt = nil
	roleTemplate.UpdatedBy = nil
	roleTemplate.UpdatedAt = nil

	//r.log.Infof("Creating tenant role from template: %+v", roleTemplate)

	dto, err = r.CreateWithTx(ctx, tx, roleTemplate)
	if err != nil {
		return nil, err
	}

	return dto, nil
}

// Create Create a role
func (r *RoleRepo) Create(ctx context.Context, req *permissionV1.CreateRoleRequest) (err error) {
	if req == nil || req.Data == nil {
		return permissionV1.ErrorBadRequest("invalid parameter")
	}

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

	_, err = r.CreateWithTx(ctx, tx, req.GetData())
	return err
}

// CreateWithTx Create a role
func (r *RoleRepo) CreateWithTx(ctx context.Context, tx *ent.Tx, data *permissionV1.Role) (dto *permissionV1.Role, err error) {
	if data == nil {
		return nil, permissionV1.ErrorBadRequest("invalid parameter")
	}

	builder := tx.Role.Create().
		SetNillableTenantID(data.TenantId).
		SetNillableName(data.Name).
		SetNillableCode(data.Code).
		SetNillableSortOrder(data.SortOrder).
		SetNillableIsProtected(data.IsProtected).
		SetNillableType(r.typeConverter.ToEntity(data.Type)).
		SetNillableStatus(r.statusConverter.ToEntity(data.Status)).
		SetNillableDescription(data.Description).
		SetNillableCreatedBy(data.CreatedBy).
		SetCreatedAt(time.Now())

	if data.Id != nil {
		builder.SetID(data.GetId())
	}

	var ret *ent.Role
	if ret, err = builder.Save(ctx); err != nil {
		r.log.Errorf("insert role failed: %s", err.Error())
		return nil, permissionV1.ErrorInternalServerError("insert role failed")
	}

	// Create role metadata
	var isTemplate bool
	var scope *permissionV1.RoleMetadata_Scope
	switch data.GetType() {
	case permissionV1.Role_SYSTEM:
		scope = permissionV1.RoleMetadata_PLATFORM.Enum()
	case permissionV1.Role_TEMPLATE:
		scope = permissionV1.RoleMetadata_PLATFORM.Enum()
		isTemplate = true
	case permissionV1.Role_TENANT:
		scope = permissionV1.RoleMetadata_TENANT.Enum()
	}

	var templateFor string
	if isTemplate {
		templateFor = constants.ExtractRoleCodeFromTemplate(data.GetCode())
	}
	if err = r.roleMetadataRepo.Create(ctx, tx, &permissionV1.RoleMetadata{
		RoleId:      trans.Ptr(ret.ID),
		TenantId:    data.TenantId,
		CreatedBy:   data.CreatedBy,
		IsTemplate:  trans.Ptr(isTemplate),
		TemplateFor: trans.Ptr(templateFor),
		SyncPolicy:  permissionV1.RoleMetadata_AUTO.Enum(),
		Scope:       scope,
	}); err != nil {
		r.log.Errorf("create role metadata failed: %s", err.Error())
		return nil, permissionV1.ErrorInternalServerError("create role metadata failed")
	}

	// Assign permissions to the role
	if len(data.Permissions) > 0 {
		if err = r.assignPermissionsToRole(ctx, tx,
			data.GetTenantId(), data.GetCreatedBy(),
			ret.ID, data.Permissions); err != nil {
			r.log.Errorf("assign permissions to role failed: %s", err.Error())
			return nil, permissionV1.ErrorInternalServerError("assign permissions to role failed")
		}
	}

	return r.mapper.ToDTO(ret), nil
}

// Update Update role information
func (r *RoleRepo) Update(ctx context.Context, req *permissionV1.UpdateRoleRequest) (err error) {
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
			createReq := &permissionV1.CreateRoleRequest{Data: req.Data}
			createReq.Data.CreatedBy = createReq.Data.UpdatedBy
			createReq.Data.UpdatedBy = nil
			return r.Create(ctx, createReq)
		}
	}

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

	// permissions is a relation field (stored in sys_role_permissions), not a column of sys_roles.
	// If left in updateMask, an empty value is treated as a nil field and generates `SET permissions=NULL` SQL, causing a column-not-found error.
	// Relations are maintained separately by ReplacePermissions below.
	// Also record whether permissions need processing (the user submitted permission items in the form, including the clear case).
	updatePermissions := req.UpdateMask != nil && hasPath("permissions", req.UpdateMask)
	if req.UpdateMask != nil {
		req.UpdateMask.Paths = utils.FilterBlacklist(req.UpdateMask.GetPaths(), []string{
			"permissions",
		})
	}

	var entity *permissionV1.Role
	builder := tx.Role.UpdateOneID(req.GetId())
	// Tenant scope: only update the current tenant's roles to avoid modifying other tenants' roles (system roles have nil tenant, added via the hasTenant condition)
	if tid, hasTenant := maybeTenantFromViewer(ctx); hasTenant {
		builder.Where(role.TenantIDEQ(tid))
	}
	callerUserID, hasUser := viewerUserIDFromContext(ctx)
	entity, err = r.repository.UpdateOne(ctx, builder, req.Data, req.GetUpdateMask(),
		func(dto *permissionV1.Role) {
			builder.
				SetNillableName(req.Data.Name).
				SetNillableCode(req.Data.Code).
				SetNillableSortOrder(req.Data.SortOrder).
				SetNillableIsProtected(req.Data.IsProtected).
				SetNillableType(r.typeConverter.ToEntity(req.Data.Type)).
				SetNillableStatus(r.statusConverter.ToEntity(req.Data.Status)).
				SetNillableDescription(req.Data.Description).
				SetUpdatedAt(time.Now())
			// updated_by is forced to the caller's identity to ensure truthful audit attribution; ignore the client value
			if hasUser {
				builder.SetUpdatedBy(callerUserID)
			}
		},
		func(s *sql.Selector) {
			s.Where(sql.EQ(role.FieldID, req.GetId()))
		},
	)
	if err != nil {
		r.log.Errorf("update role failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("update role failed")
	}

	// Upgrade the role metadata template version
	if err = r.roleMetadataRepo.UpgradeTemplateVersion(ctx, tx, req.GetId()); err != nil {
		r.log.Errorf("upgrade role metadata template version failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("upgrade role metadata template version failed")
	}

	// Handle permission relations: whenever the user submitted permission items (including the clear case), replace the role's permissions as a whole.
	// Use entity.GetTenantId() to avoid a nil dereference panic for the SYSTEM role (TenantId is nil).
	if updatePermissions {
		if err = r.rolePermissionRepo.ReplacePermissions(ctx, tx,
			entity.GetTenantId(), req.Data.GetUpdatedBy(),
			req.GetId(), req.Data.Permissions); err != nil {
			r.log.Errorf("assign permissions to role failed: %s", err.Error())
			return permissionV1.ErrorInternalServerError("assign permissions to role failed")
		}
	}

	return nil
}

// Delete Delete a role
func (r *RoleRepo) Delete(ctx context.Context, req *permissionV1.DeleteRoleRequest) (err error) {
	if req == nil {
		return permissionV1.ErrorBadRequest("invalid parameter")
	}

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

	roleQuery := tx.Role.Query().Where(role.IDEQ(req.GetId()))
	// Tenant scope: only query the current tenant's roles to avoid deleting other tenants' roles (system roles have nil tenant, added via the hasTenant condition)
	if tid, hasTenant := maybeTenantFromViewer(ctx); hasTenant {
		roleQuery.Where(role.TenantIDEQ(tid))
	}
	ret, err := roleQuery.Only(ctx)
	if err != nil {
		r.log.Errorf("get role failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("get role failed")
	}

	// Protected roles cannot be deleted
	if ret.IsProtected != nil && *ret.IsProtected {
		return permissionV1.ErrorForbidden("protected role cannot be deleted")
	}

	// Delete the role record
	roleDel := tx.Role.Delete().Where(role.IDEQ(req.GetId()))
	if tid, hasTenant := maybeTenantFromViewer(ctx); hasTenant {
		roleDel.Where(role.TenantIDEQ(tid))
	}
	if _, err = roleDel.Exec(ctx); err != nil {
		r.log.Errorf("delete role failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("delete role failed")
	}

	if err = r.rolePermissionRepo.CleanPermissions(ctx, tx, req.GetId()); err != nil {
		return err
	}

	return nil
}

// ListPermissionIDsByRoleIDs Get permission IDs by role ID list
func (r *RoleRepo) ListPermissionIDsByRoleIDs(ctx context.Context, roleIDs []uint32) ([]uint32, error) {
	return r.rolePermissionRepo.ListPermissionIDsByRoleIDs(ctx, roleIDs)
}

// ListPermissionIDsByRoleCodes Get permission IDs by role code list
func (r *RoleRepo) ListPermissionIDsByRoleCodes(ctx context.Context, roleCodes []string) ([]uint32, error) {
	roleIDs, err := r.ListRoleIDsByRoleCodes(ctx, roleCodes)
	if err != nil {
		return nil, err
	}

	return r.rolePermissionRepo.ListPermissionIDsByRoleIDs(ctx, roleIDs)
}

func (r *RoleRepo) ListPermissionIDsByUserID(ctx context.Context, userID uint32) ([]uint32, error) {
	roleIDs, err := r.userRoleRepo.ListRoleIDs(ctx, userID, false)
	if err != nil {
		return nil, err
	}

	return r.rolePermissionRepo.ListPermissionIDsByRoleIDs(ctx, roleIDs)
}

// assignPermissionCodesToRole Assign permission codes to a role
func (r *RoleRepo) assignPermissionCodesToRole(ctx context.Context, tx *ent.Tx,
	tenantID, operatorID uint32,
	roleID uint32,
	codes []string,
) error {
	ids, err := r.permissionRepo.GetPermissionIDsByCodesWithTx(ctx, tx, codes)
	if err != nil {
		return err
	}

	return r.rolePermissionRepo.AssignPermissions(ctx, tx, tenantID, operatorID, roleID, ids)
}

// assignPermissionsToRole Assign permissions to a role
func (r *RoleRepo) assignPermissionsToRole(ctx context.Context, tx *ent.Tx,
	tenantID, operatorID uint32,
	roleID uint32,
	permissionIDs []uint32,
) error {
	return r.rolePermissionRepo.AssignPermissions(ctx, tx, tenantID, operatorID, roleID, permissionIDs)
}

// GetRolePermissionApiIDs Get the permission API resource IDs associated with a role
func (r *RoleRepo) GetRolePermissionApiIDs(ctx context.Context, roleID uint32) ([]uint32, error) {
	permissionIDs, err := r.rolePermissionRepo.ListPermissionIDs(ctx, roleID)
	if err != nil {
		return nil, err
	}

	apiIDs, err := r.permissionRepo.ListApiIDsByPermissionIDs(ctx, permissionIDs)
	if err != nil {
		return nil, err
	}

	return apiIDs, nil
}

// GetRolePermissionMenuIDs Get the permission menu IDs associated with a role
func (r *RoleRepo) GetRolePermissionMenuIDs(ctx context.Context, roleID uint32) ([]uint32, error) {
	permissionIDs, err := r.rolePermissionRepo.ListPermissionIDs(ctx, roleID)
	if err != nil {
		return nil, err
	}

	menuIDs, err := r.permissionRepo.ListMenuIDsByPermissionIDs(ctx, permissionIDs)
	if err != nil {
		return nil, err
	}

	return menuIDs, nil
}

// GetRolesPermissionMenuIDs Get the permission menu IDs associated with multiple roles
func (r *RoleRepo) GetRolesPermissionMenuIDs(ctx context.Context, roleIDs []uint32) ([]uint32, error) {
	permissionIDs, err := r.rolePermissionRepo.ListPermissionIDsByRoleIDs(ctx, roleIDs)
	if err != nil {
		return nil, err
	}

	menuIDs, err := r.permissionRepo.ListMenuIDsByPermissionIDs(ctx, permissionIDs)
	if err != nil {
		return nil, err
	}

	return menuIDs, nil
}

// CanAssignRole Check whether a role can be assigned (not protected and enabled)
func (r *RoleRepo) CanAssignRole(ctx context.Context, roleID uint32) (bool, error) {
	aRole, err := r.Get(ctx, &permissionV1.GetRoleRequest{QueryBy: &permissionV1.GetRoleRequest_Id{Id: roleID}})
	if err != nil {
		return false, err
	}

	// Check whether the role is enabled
	if aRole.GetStatus() != permissionV1.Role_ON {
		return false, permissionV1.ErrorForbidden("Role is disabled; assignment is not allowed")
	}

	metadata, err := r.roleMetadataRepo.Get(ctx, roleID)
	if err != nil {
		return false, err
	}

	// Check whether the role is a template role
	if metadata.GetIsTemplate() {
		return false, permissionV1.ErrorForbidden("Role templates cannot be assigned")
	}

	// Check whether the role is a sync-blocking role
	if metadata.GetSyncPolicy() == permissionV1.RoleMetadata_BLOCKED {
		return false, permissionV1.ErrorForbidden("This role blocks synchronization and cannot be assigned")
	}

	// Check whether the role is a platform admin template role
	if metadata.GetTemplateFor() == constants.PlatformAdminRoleCode {
		return false, permissionV1.ErrorForbidden("The platform administrator template role cannot be assigned")
	}

	return true, nil
}
