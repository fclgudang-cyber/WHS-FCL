package data

import (
	"context"
	"fmt"

	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/api"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/apiauditlog"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/approvalflow"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/approvalflowstep"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/approvalrequest"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/dataaccessauditlog"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/dictentry"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/dictentryi18n"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/dicttype"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/file"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/internalmessage"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/internalmessagecategory"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/internalmessagerecipient"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/loginauditlog"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/loginpolicy"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/membership"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/membershiporgunit"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/membershipposition"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/membershiprole"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/menu"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/operationauditlog"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/order"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/orderline"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/orgunit"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/permission"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/permissionapi"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/permissionauditlog"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/permissiongroup"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/permissionmenu"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/permissionpolicy"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/pickingbasket"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/pickingcart"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/pickingtask"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/pickingtaskitem"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/pickingtasklog"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/policyevaluationlog"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/position"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/product"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/purchase"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/purchaseline"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/role"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/rolemetadata"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/rolepermission"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/sortbasket"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/sortsession"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/stocklocation"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/stocklot"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/stockmove"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/stockmoveline"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/stockpicking"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/stockquant"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/task"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/user"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/usercredential"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/userorgunit"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/userposition"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/userrole"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/warehouse"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/wave"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/waveitem"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/waveorder"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/wavesetting"
)

// deleteTenantCascade removes every row scoped to the tenant before the tenant row itself is deleted.
// Without this, rows referencing a deleted tenant become orphans and can never be queried again.
func deleteTenantCascade(ctx context.Context, tx *ent.Tx, tenantID uint32) error {
	if _, err := tx.ApiAuditLog.Delete().Where(apiauditlog.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data apiauditlog: %w", err)
	}
	if _, err := tx.Api.Delete().Where(api.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data api: %w", err)
	}
	if _, err := tx.ApprovalFlowStep.Delete().Where(approvalflowstep.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data approvalflowstep: %w", err)
	}
	if _, err := tx.ApprovalFlow.Delete().Where(approvalflow.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data approvalflow: %w", err)
	}
	if _, err := tx.ApprovalRequest.Delete().Where(approvalrequest.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data approvalrequest: %w", err)
	}
	if _, err := tx.DataAccessAuditLog.Delete().Where(dataaccessauditlog.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data dataaccessauditlog: %w", err)
	}
	if _, err := tx.DictEntryI18n.Delete().Where(dictentryi18n.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data dictentryi18n: %w", err)
	}
	if _, err := tx.DictEntry.Delete().Where(dictentry.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data dictentry: %w", err)
	}
	if _, err := tx.DictType.Delete().Where(dicttype.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data dicttype: %w", err)
	}
	if _, err := tx.File.Delete().Where(file.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data file: %w", err)
	}
	if _, err := tx.InternalMessageRecipient.Delete().Where(internalmessagerecipient.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data internalmessagerecipient: %w", err)
	}
	if _, err := tx.InternalMessageCategory.Delete().Where(internalmessagecategory.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data internalmessagecategory: %w", err)
	}
	if _, err := tx.InternalMessage.Delete().Where(internalmessage.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data internalmessage: %w", err)
	}
	if _, err := tx.LoginAuditLog.Delete().Where(loginauditlog.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data loginauditlog: %w", err)
	}
	if _, err := tx.LoginPolicy.Delete().Where(loginpolicy.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data loginpolicy: %w", err)
	}
	if _, err := tx.MembershipOrgUnit.Delete().Where(membershiporgunit.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data membershiporgunit: %w", err)
	}
	if _, err := tx.MembershipPosition.Delete().Where(membershipposition.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data membershipposition: %w", err)
	}
	if _, err := tx.MembershipRole.Delete().Where(membershiprole.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data membershiprole: %w", err)
	}
	if _, err := tx.Membership.Delete().Where(membership.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data membership: %w", err)
	}
	if _, err := tx.Menu.Delete().Where(menu.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data menu: %w", err)
	}
	if _, err := tx.OperationAuditLog.Delete().Where(operationauditlog.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data operationauditlog: %w", err)
	}
	if _, err := tx.OrderLine.Delete().Where(orderline.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data orderline: %w", err)
	}
	if _, err := tx.Order.Delete().Where(order.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data order: %w", err)
	}
	if _, err := tx.OrgUnit.Delete().Where(orgunit.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data orgunit: %w", err)
	}
	if _, err := tx.PermissionApi.Delete().Where(permissionapi.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data permissionapi: %w", err)
	}
	if _, err := tx.PermissionMenu.Delete().Where(permissionmenu.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data permissionmenu: %w", err)
	}
	if _, err := tx.PermissionPolicy.Delete().Where(permissionpolicy.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data permissionpolicy: %w", err)
	}
	if _, err := tx.PermissionAuditLog.Delete().Where(permissionauditlog.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data permissionauditlog: %w", err)
	}
	if _, err := tx.PermissionGroup.Delete().Where(permissiongroup.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data permissiongroup: %w", err)
	}
	if _, err := tx.Permission.Delete().Where(permission.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data permission: %w", err)
	}
	if _, err := tx.PickingTaskItem.Delete().Where(pickingtaskitem.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data pickingtaskitem: %w", err)
	}
	if _, err := tx.PickingTaskLog.Delete().Where(pickingtasklog.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data pickingtasklog: %w", err)
	}
	if _, err := tx.PickingTask.Delete().Where(pickingtask.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data pickingtask: %w", err)
	}
	if _, err := tx.PickingBasket.Delete().Where(pickingbasket.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data pickingbasket: %w", err)
	}
	if _, err := tx.PickingCart.Delete().Where(pickingcart.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data pickingcart: %w", err)
	}
	if _, err := tx.PolicyEvaluationLog.Delete().Where(policyevaluationlog.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data policyevaluationlog: %w", err)
	}
	if _, err := tx.Position.Delete().Where(position.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data position: %w", err)
	}
	if _, err := tx.Product.Delete().Where(product.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data product: %w", err)
	}
	if _, err := tx.PurchaseLine.Delete().Where(purchaseline.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data purchaseline: %w", err)
	}
	if _, err := tx.Purchase.Delete().Where(purchase.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data purchase: %w", err)
	}
	if _, err := tx.RolePermission.Delete().Where(rolepermission.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data rolepermission: %w", err)
	}
	if _, err := tx.RoleMetadata.Delete().Where(rolemetadata.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data rolemetadata: %w", err)
	}
	if _, err := tx.Role.Delete().Where(role.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data role: %w", err)
	}
	if _, err := tx.SortBasket.Delete().Where(sortbasket.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data sortbasket: %w", err)
	}
	if _, err := tx.SortSession.Delete().Where(sortsession.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data sortsession: %w", err)
	}
	if _, err := tx.StockLocation.Delete().Where(stocklocation.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data stocklocation: %w", err)
	}
	if _, err := tx.StockLot.Delete().Where(stocklot.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data stocklot: %w", err)
	}
	if _, err := tx.StockMoveLine.Delete().Where(stockmoveline.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data stockmoveline: %w", err)
	}
	if _, err := tx.StockMove.Delete().Where(stockmove.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data stockmove: %w", err)
	}
	if _, err := tx.StockPicking.Delete().Where(stockpicking.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data stockpicking: %w", err)
	}
	if _, err := tx.StockQuant.Delete().Where(stockquant.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data stockquant: %w", err)
	}
	if _, err := tx.Task.Delete().Where(task.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data task: %w", err)
	}
	if _, err := tx.UserCredential.Delete().Where(usercredential.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data usercredential: %w", err)
	}
	if _, err := tx.UserOrgUnit.Delete().Where(userorgunit.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data userorgunit: %w", err)
	}
	if _, err := tx.UserPosition.Delete().Where(userposition.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data userposition: %w", err)
	}
	if _, err := tx.UserRole.Delete().Where(userrole.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data userrole: %w", err)
	}
	if _, err := tx.User.Delete().Where(user.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data user: %w", err)
	}
	if _, err := tx.Warehouse.Delete().Where(warehouse.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data warehouse: %w", err)
	}
	if _, err := tx.WaveItem.Delete().Where(waveitem.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data waveitem: %w", err)
	}
	if _, err := tx.WaveOrder.Delete().Where(waveorder.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data waveorder: %w", err)
	}
	if _, err := tx.Wave.Delete().Where(wave.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data wave: %w", err)
	}
	if _, err := tx.WaveSetting.Delete().Where(wavesetting.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		return fmt.Errorf("delete tenant data wavesetting: %w", err)
	}
	return nil
}
