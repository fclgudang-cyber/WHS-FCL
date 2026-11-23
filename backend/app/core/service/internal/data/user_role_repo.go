package data

import (
	"context"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	entCrud "github.com/tx7do/go-crud/entgo"
	"github.com/tx7do/go-utils/mapper"
	"github.com/tx7do/go-utils/timeutil"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/predicate"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/userrole"

	permissionV1 "github.com/Mikdad-Force/Ghost/api/gen/go/permission/service/v1"
)

type UserRoleRepo struct {
	log             *log.Helper
	entClient       *entCrud.EntClient[*ent.Client]
	statusConverter *mapper.EnumTypeConverter[permissionV1.UserRole_Status, userrole.Status]
	mapper          *mapper.CopierMapper[permissionV1.UserRole, ent.UserRole]
}

func NewUserRoleRepo(ctx *bootstrap.Context, entClient *entCrud.EntClient[*ent.Client]) *UserRoleRepo {
	return &UserRoleRepo{
		log:       ctx.NewLoggerHelper("user-role/repo/core-service"),
		entClient: entClient,
		statusConverter: mapper.NewEnumTypeConverter[permissionV1.UserRole_Status, userrole.Status](
			permissionV1.UserRole_Status_name,
			permissionV1.UserRole_Status_value,
		),
		mapper: mapper.NewCopierMapper[permissionV1.UserRole, ent.UserRole](),
	}
}

// AssignRolesToUser assign roles to a user in a separate transaction (replaces old associations).
// used by the RoleService.AssignRolesToUser RPC; the caller does not need to provide a transaction.
func (r *UserRoleRepo) AssignRolesToUser(ctx context.Context, userID uint32, datas []*permissionV1.UserRole) error {
	tx, err := r.entClient.Client().Tx(ctx)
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

	return r.AssignUserRoles(ctx, tx, userID, datas)
}

// CleanRelationsByUserID delete all role associations of a member
func (r *UserRoleRepo) CleanRelationsByUserID(ctx context.Context, tx *ent.Tx, userID uint32) error {
	if userID == 0 {
		return nil
	}

	if _, err := tx.UserRole.Delete().
		Where(
			userrole.UserIDEQ(userID),
		).
		Exec(ctx); err != nil {
		r.log.Errorf("delete old user roles failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("delete old user roles failed")
	}
	return nil
}

// CleanRelationsByUserIDs delete all role associations of multiple members
func (r *UserRoleRepo) CleanRelationsByUserIDs(ctx context.Context, tx *ent.Tx, userIDs []uint32) error {
	if len(userIDs) == 0 {
		return nil
	}

	if _, err := tx.UserRole.Delete().
		Where(
			userrole.UserIDIn(userIDs...),
		).
		Exec(ctx); err != nil {
		r.log.Errorf("delete old user roles by user ids failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("delete old user roles by user ids failed")
	}
	return nil
}

// CleanRelationsByRoleID delete all user associations of a role
func (r *UserRoleRepo) CleanRelationsByRoleID(ctx context.Context, tx *ent.Tx, roleID uint32) error {
	if roleID == 0 {
		return nil
	}

	if _, err := tx.UserRole.Delete().
		Where(
			userrole.RoleIDEQ(roleID),
		).
		Exec(ctx); err != nil {
		r.log.Errorf("delete old user roles by role id failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("delete old user roles by role id failed")
	}
	return nil
}

// CleanRelationsByRoleIDs delete all user associations of multiple roles
func (r *UserRoleRepo) CleanRelationsByRoleIDs(ctx context.Context, tx *ent.Tx, roleIDs []uint32) error {
	if len(roleIDs) == 0 {
		return nil
	}

	if _, err := tx.UserRole.Delete().
		Where(
			userrole.RoleIDIn(roleIDs...),
		).
		Exec(ctx); err != nil {
		r.log.Errorf("delete old user roles by role ids failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("delete old user roles by role ids failed")
	}
	return nil
}

// RemoveRolesFromUser remove roles from a user
func (r *UserRoleRepo) RemoveRolesFromUser(ctx context.Context, userID uint32, roleIDs []uint32) error {
	if len(roleIDs) == 0 || userID == 0 {
		return nil
	}

	// tenant scope: only delete this tenant's user_role associations, to avoid stripping privileges across tenants
	preds := []predicate.UserRole{
		userrole.UserIDEQ(userID),
		userrole.RoleIDIn(roleIDs...),
	}
	if tid, hasTenant := maybeTenantFromViewer(ctx); hasTenant {
		preds = append(preds, userrole.TenantIDEQ(tid))
	}

	_, err := r.entClient.Client().UserRole.Delete().
		Where(userrole.And(preds...)).
		Exec(ctx)
	if err != nil {
		r.log.Errorf("remove roles from user failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("remove roles from user failed")
	}
	return nil
}

// AssignUserRole assign a role
func (r *UserRoleRepo) AssignUserRole(ctx context.Context, tx *ent.Tx, data *permissionV1.UserRole) error {
	if data == nil {
		return nil
	}

	now := time.Now()

	_, err := tx.UserRole.
		Create().
		SetUserID(data.GetUserId()).
		SetRoleID(data.GetRoleId()).
		SetNillableStatus(r.statusConverter.ToEntity(data.Status)).
		SetNillableAssignedBy(data.AssignedBy).
		SetNillableAssignedAt(timeutil.TimestamppbToTime(data.AssignedAt)).
		SetNillableIsPrimary(data.IsPrimary).
		SetNillableStartAt(timeutil.TimestamppbToTime(data.StartAt)).
		SetNillableEndAt(timeutil.TimestamppbToTime(data.EndAt)).
		SetCreatedAt(now).
		SetNillableCreatedBy(data.CreatedBy).
		Save(ctx)
	if err != nil {
		r.log.Errorf("assign role to user failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("assign role to user failed")
	}

	return nil
}

// AssignUserRoles assign roles
func (r *UserRoleRepo) AssignUserRoles(ctx context.Context, tx *ent.Tx, userID uint32, datas []*permissionV1.UserRole) error {
	if len(datas) == 0 || userID == 0 {
		return nil
	}

	var err error

	// delete all old associations of the user
	if err = r.CleanRelationsByUserID(ctx, tx, userID); err != nil {
		return permissionV1.ErrorInternalServerError("clean old user roles failed")
	}

	now := time.Now()

	var userRoleCreates []*ent.UserRoleCreate
	for _, data := range datas {
		if data.StartAt == nil {
			data.StartAt = timeutil.TimeToTimestamppb(&now)
		}

		rm := tx.UserRole.
			Create().
			SetNillableTenantID(data.TenantId).
			SetUserID(userID).
			SetRoleID(data.GetRoleId()).
			SetNillableStatus(r.statusConverter.ToEntity(data.Status)).
			SetNillableAssignedBy(data.AssignedBy).
			SetNillableAssignedAt(timeutil.TimestamppbToTime(data.AssignedAt)).
			SetNillableIsPrimary(data.IsPrimary).
			SetNillableStartAt(timeutil.TimestamppbToTime(data.StartAt)).
			SetNillableEndAt(timeutil.TimestamppbToTime(data.EndAt)).
			SetCreatedAt(now).
			SetNillableCreatedBy(data.CreatedBy)
		userRoleCreates = append(userRoleCreates, rm)
	}

	_, err = tx.UserRole.CreateBulk(userRoleCreates...).Save(ctx)
	if err != nil {
		r.log.Errorf("assign roles to user failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("assign roles to user failed")
	}

	return nil
}

// ListRoleIDs get a user's role IDs
func (r *UserRoleRepo) ListRoleIDs(ctx context.Context, userID uint32, excludeExpired bool) ([]uint32, error) {
	if userID == 0 {
		return []uint32{}, nil
	}

	q := r.entClient.Client().Debug().UserRole.Query().
		Where(
			userrole.UserIDEQ(userID),
		)

	if excludeExpired {
		now := time.Now()
		q = q.Where(
			userrole.Or(
				userrole.EndAtIsNil(),
				userrole.EndAtGT(now),
			),
		)
	}

	intIDs, err := q.
		Select(userrole.FieldRoleID).
		Ints(ctx)
	if err != nil {
		r.log.Errorf("query role ids by user id failed: %s", err.Error())
		return nil, permissionV1.ErrorInternalServerError("query role ids by user id failed")
	}
	ids := make([]uint32, len(intIDs))
	for i, v := range intIDs {
		ids[i] = uint32(v)
	}
	return ids, nil
}

// ListByUserID get all UserRole binding records for a user (including metadata).
func (r *UserRoleRepo) ListByUserID(ctx context.Context, userID uint32, includeExpired bool) ([]*permissionV1.UserRole, error) {
	if userID == 0 {
		return nil, nil
	}

	q := r.entClient.Client().UserRole.Query().
		Where(userrole.UserIDEQ(userID))

	if !includeExpired {
		now := time.Now()
		q = q.Where(
			userrole.Or(
				userrole.EndAtIsNil(),
				userrole.EndAtGT(now),
			),
		)
	}

	entities, err := q.All(ctx)
	if err != nil {
		r.log.Errorf("query user roles by user id failed: %s", err.Error())
		return nil, permissionV1.ErrorInternalServerError("query user roles failed")
	}

	dtos := make([]*permissionV1.UserRole, 0, len(entities))
	for _, entity := range entities {
		dtos = append(dtos, r.mapper.ToDTO(entity))
	}
	return dtos, nil
}

// ListUserIDs get the user IDs associated with a role
func (r *UserRoleRepo) ListUserIDs(ctx context.Context, roleID uint32, excludeExpired bool) ([]uint32, error) {
	if roleID == 0 {
		return []uint32{}, nil
	}

	q := r.entClient.Client().UserRole.Query().
		Where(
			userrole.RoleIDEQ(roleID),
		)

	if excludeExpired {
		now := time.Now()
		q = q.Where(
			userrole.Or(
				userrole.EndAtIsNil(),
				userrole.EndAtGT(now),
			),
		)
	}

	intIDs, err := q.
		Select(userrole.FieldUserID).
		Ints(ctx)
	if err != nil {
		r.log.Errorf("query user ids by role id failed: %s", err.Error())
		return nil, permissionV1.ErrorInternalServerError("query user ids by role id failed")
	}
	ids := make([]uint32, len(intIDs))
	for i, v := range intIDs {
		ids[i] = uint32(v)
	}
	return ids, nil
}

// ListUserIDsByRoleIDs get the user IDs associated with multiple roles
func (r *UserRoleRepo) ListUserIDsByRoleIDs(ctx context.Context, roleIDs []uint32, excludeExpired bool) ([]uint32, error) {
	if len(roleIDs) == 0 {
		return nil, nil
	}

	q := r.entClient.Client().UserRole.Query().
		Where(
			userrole.RoleIDIn(roleIDs...),
		)

	if excludeExpired {
		now := time.Now()
		q = q.Where(
			userrole.Or(
				userrole.EndAtIsNil(),
				userrole.EndAtGT(now),
			),
		)
	}

	intIDs, err := q.
		Select(userrole.FieldUserID).
		Ints(ctx)
	if err != nil {
		r.log.Errorf("query user ids by role ids failed: %s", err.Error())
		return nil, permissionV1.ErrorInternalServerError("query user ids by role ids failed")
	}
	ids := make([]uint32, len(intIDs))
	for i, v := range intIDs {
		ids[i] = uint32(v)
	}
	return ids, nil
}
