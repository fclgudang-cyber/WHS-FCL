package data

import (
	"context"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	entCrud "github.com/tx7do/go-crud/entgo"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/permissionmenu"

	permissionV1 "github.com/Mikdad-Force/Ghost/api/gen/go/permission/service/v1"
)

type PermissionMenuRepo struct {
	log       *log.Helper
	entClient *entCrud.EntClient[*ent.Client]
}

func NewPermissionMenuRepo(ctx *bootstrap.Context, entClient *entCrud.EntClient[*ent.Client]) *PermissionMenuRepo {
	return &PermissionMenuRepo{
		log:       ctx.NewLoggerHelper("permission-menu/repo/core-service"),
		entClient: entClient,
	}
}

// CleanMenus Clear all menus of a permission
func (r *PermissionMenuRepo) CleanMenus(
	ctx context.Context,
	tx *ent.Tx,
	permissionIDs []uint32,
) error {
	delBuilder := tx.PermissionMenu.Delete().Where(permissionmenu.PermissionIDIn(permissionIDs...))
	if tid, hasTenant := maybeTenantFromViewer(ctx); hasTenant {
		delBuilder.Where(permissionmenu.TenantIDEQ(tid))
	}
	if _, err := delBuilder.Exec(ctx); err != nil {
		r.log.Errorf("delete old permission menus failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("delete old permission menus failed")
	}
	return nil
}

// CleanNotExistMenus Clear non-existent menus from a permission
func (r *PermissionMenuRepo) CleanNotExistMenus(
	ctx context.Context,
	tx *ent.Tx,
	permissionID uint32,
	menuIDs []uint32,
) error {
	delBuilder := tx.PermissionMenu.Delete().
		Where(
			permissionmenu.MenuIDNotIn(menuIDs...),
			permissionmenu.PermissionIDEQ(permissionID),
		)
	if tid, hasTenant := maybeTenantFromViewer(ctx); hasTenant {
		delBuilder.Where(permissionmenu.TenantIDEQ(tid))
	}
	if _, err := delBuilder.Exec(ctx); err != nil {
		r.log.Errorf("clean not exists permission menus failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("clean not exists permission menus failed")
	}
	return nil
}

// AssignMenus Assign menus to a permission
func (r *PermissionMenuRepo) AssignMenus(ctx context.Context, permissionID uint32, menuIDs []uint32) (err error) {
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

	if err = r.CleanNotExistMenus(ctx, tx, permissionID, menuIDs); err != nil {

	}

	return r.AssignMenusWithTx(ctx, tx, permissionID, menuIDs)
}

// AssignMenusWithTx Assign menus to a permission
func (r *PermissionMenuRepo) AssignMenusWithTx(ctx context.Context, tx *ent.Tx, permissionID uint32, menuIDs []uint32) error {
	if len(menuIDs) == 0 {
		return nil
	}

	now := time.Now()

	for _, menuID := range menuIDs {
		pm := tx.PermissionMenu.
			Create().
			SetPermissionID(permissionID).
			SetMenuID(menuID).
			SetCreatedAt(now).
			OnConflictColumns(
				permissionmenu.FieldPermissionID,
				permissionmenu.FieldMenuID,
			).
			UpdateNewValues().
			SetUpdatedAt(now)
		if err := pm.Exec(ctx); err != nil {
			r.log.Errorf("assign permission menuIDs failed: %s", err.Error())
			return permissionV1.ErrorInternalServerError("assign permission menuIDs failed")
		}
	}

	return nil
}

// ListMenuIDs List the menu IDs associated with a permission
func (r *PermissionMenuRepo) ListMenuIDs(ctx context.Context, permissionIDs []uint32) ([]uint32, error) {
	q := r.entClient.Client().PermissionMenu.
		Query().
		Where(
			permissionmenu.PermissionIDIn(permissionIDs...),
		)

	intIDs, err := q.
		Select(permissionmenu.FieldMenuID).
		Ints(ctx)
	if err != nil {
		r.log.Errorf("list permission menus by permission id failed: %s", err.Error())
		return nil, permissionV1.ErrorInternalServerError("list permission menus by permission id failed")
	}

	ids := make([]uint32, len(intIDs))
	for i, v := range intIDs {
		ids[i] = uint32(v)
	}
	return ids, nil
}

// Truncate Clear table data
func (r *PermissionMenuRepo) Truncate(ctx context.Context) error {
	builder := r.entClient.Client().PermissionMenu.Delete().
		Where(
			permissionmenu.PermissionIDNotIn(1, 2, 3),
		)

	if _, err := builder.Exec(ctx); err != nil {
		r.log.Errorf("failed to truncate permission menu table: %s", err.Error())
		return permissionV1.ErrorInternalServerError("truncate failed")
	}

	return nil
}

// Delete Delete the menus associated with a permission
func (r *PermissionMenuRepo) Delete(ctx context.Context, permissionID uint32) error {
	delBuilder := r.entClient.Client().PermissionMenu.Delete().Where(permissionmenu.PermissionIDEQ(permissionID))
	if tid, hasTenant := maybeTenantFromViewer(ctx); hasTenant {
		delBuilder.Where(permissionmenu.TenantIDEQ(tid))
	}
	if _, err := delBuilder.Exec(ctx); err != nil {
		r.log.Errorf("failed to delete permission menu by permission id: %s", err.Error())
		return permissionV1.ErrorInternalServerError("delete failed")
	}

	return nil
}

func (r *PermissionMenuRepo) DeleteByPermissionIDs(ctx context.Context, permissionIDs []uint32) error {
	delBuilder := r.entClient.Client().PermissionMenu.Delete().Where(permissionmenu.PermissionIDIn(permissionIDs...))
	if tid, hasTenant := maybeTenantFromViewer(ctx); hasTenant {
		delBuilder.Where(permissionmenu.TenantIDEQ(tid))
	}
	if _, err := delBuilder.Exec(ctx); err != nil {
		r.log.Errorf("delete permission menus by permission ids failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("delete permission menus by permission ids failed")
	}
	return nil
}

// CleanByPermissionIDs Transactional cascading cleanup: delete permission_menu rows associated with the given permissions.
// Only call within the permission deletion transaction to commit/roll back together with the main delete.
func (r *PermissionMenuRepo) CleanByPermissionIDs(
	ctx context.Context,
	tx *ent.Tx,
	permissionIDs []uint32,
) error {
	if len(permissionIDs) == 0 {
		return nil
	}
	if _, err := tx.PermissionMenu.Delete().
		Where(
			permissionmenu.PermissionIDIn(permissionIDs...),
		).
		Exec(ctx); err != nil {
		r.log.Errorf("delete permission menus by permission ids failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("delete permission menus by permission ids failed")
	}
	return nil
}

// AssignMenu Assign a menu to a permission
func (r *PermissionMenuRepo) AssignMenu(ctx context.Context, permissionID uint32, menuID uint32) error {
	now := time.Now()

	pm := r.entClient.Client().PermissionMenu.
		Create().
		SetPermissionID(permissionID).
		SetMenuID(menuID).
		SetCreatedAt(now).
		OnConflictColumns(
			permissionmenu.FieldPermissionID,
			permissionmenu.FieldMenuID,
		).
		UpdateNewValues().
		SetUpdatedAt(now)
	if err := pm.Exec(ctx); err != nil {
		return permissionV1.ErrorInternalServerError("assign permission menu failed")
	}

	return nil
}
