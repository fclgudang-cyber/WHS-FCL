package data

import (
	"context"
	"time"

	"strconv"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"github.com/tx7do/go-utils/trans"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	entCrud "github.com/tx7do/go-crud/entgo"

	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/approvalflow"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/approvalflowstep"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/role"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/userrole"

	approvalV1 "github.com/Mikdad-Force/Ghost/api/gen/go/approval/service/v1"

	appViewer "github.com/Mikdad-Force/Ghost/pkg/entgo/viewer"
)

// ApprovalFlowRepo Approval flow template repository (multi-level approval).
//
// Flow rows (apr_approval_flows) + step definitions (apr_approval_flow_steps). Steps are
// replaced as a whole with the flow (edit = delete all steps and rebuild), assembled in ascending seq order on read. Snapshot semantics:
// When an approval request is created, only the step count and flow ID are captured; in-flight requests are unaffected by later flow edits.
type ApprovalFlowRepo struct {
	entClient *entCrud.EntClient[*ent.Client]
	log       *log.Helper
}

func NewApprovalFlowRepo(ctx *bootstrap.Context, entClient *entCrud.EntClient[*ent.Client]) *ApprovalFlowRepo {
	return &ApprovalFlowRepo{
		log:       ctx.NewLoggerHelper("approval_flow/repo/core-service"),
		entClient: entClient,
	}
}

func (r *ApprovalFlowRepo) toFlowDTO(f *ent.ApprovalFlow, steps []*ent.ApprovalFlowStep) *approvalV1.ApprovalFlow {
	dto := &approvalV1.ApprovalFlow{
		Id:       &f.ID,
		BizType:  f.BizType,
		Name:     f.Name,
		TenantId: f.TenantID,
	}
	if f.Status != nil {
		dto.Status = trans.Ptr(string(*f.Status))
	}
	for _, st := range steps {
		step := &approvalV1.ApprovalFlowStep{
			Id:       &st.ID,
			Name:     st.Name,
			RoleCode: st.RoleCode,
		}
		if st.FlowID != nil {
			fid := st.FlowID
			step.FlowId = fid
		}
		if st.Seq != nil {
			seq := st.Seq
			step.Seq = seq
		}
		dto.Steps = append(dto.Steps, step)
	}
	return dto
}

// FindActiveSteps Get the step definitions of the active flow (ascending seq); returns nil if no flow exists.
func (r *ApprovalFlowRepo) FindActiveSteps(
	ctx context.Context,
	bizType string,
) (*approvalV1.ApprovalFlow, error) {
	tid, _ := maybeTenantFromViewer(ctx)

	flow, err := r.entClient.Client().ApprovalFlow.Query().
		Where(
			approvalflow.TenantIDEQ(tid),
			approvalflow.BizTypeEQ(bizType),
			approvalflow.StatusEQ(approvalflow.StatusOn),
		).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		r.log.Errorf("query approval flow failed: %s", err.Error())
		return nil, approvalV1.ErrorInternalServerError("query approval flow failed")
	}

	steps, err := r.entClient.Client().ApprovalFlowStep.Query().
		Where(approvalflowstep.FlowIDEQ(flow.ID)).
		Order(ent.Asc(approvalflowstep.FieldSeq)).
		All(ctx)
	if err != nil {
		r.log.Errorf("query approval flow steps failed: %s", err.Error())
		return nil, approvalV1.ErrorInternalServerError("query approval flow steps failed")
	}
	return r.toFlowDTO(flow, steps), nil
}

// GetStepRole Get the approver role code for a step of the flow; returns an empty string if the step is out of range or the flow is missing.
func (r *ApprovalFlowRepo) GetStepRole(
	ctx context.Context,
	flowID uint32,
	step uint32,
) (string, error) {
	st, err := r.entClient.Client().ApprovalFlowStep.Query().
		Where(
			approvalflowstep.FlowIDEQ(flowID),
			approvalflowstep.SeqEQ(step),
		).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return "", nil
		}
		r.log.Errorf("query approval flow step failed: %s", err.Error())
		return "", approvalV1.ErrorInternalServerError("query approval flow step failed")
	}
	if st.RoleCode == nil {
		return "", nil
	}
	return *st.RoleCode, nil
}

// List Flow list (including step definitions, newest first by creation + Go-side pagination; the number of flow rows is limited).
func (r *ApprovalFlowRepo) List(ctx context.Context, req *paginationV1.PagingRequest) (*approvalV1.ListApprovalFlowResponse, error) {
	if req == nil {
		return nil, approvalV1.ErrorBadRequest("invalid parameter")
	}

	tid, hasTenant := maybeTenantFromViewer(ctx)
	q := r.entClient.Client().ApprovalFlow.Query()
	if hasTenant {
		q = q.Where(approvalflow.TenantIDEQ(tid))
	}
	flows, err := q.Order(ent.Desc(approvalflow.FieldID)).All(ctx)
	if err != nil {
		r.log.Errorf("list approval flows failed: %s", err.Error())
		return nil, approvalV1.ErrorInternalServerError("list approval flows failed")
	}

	flowIDs := make([]uint32, 0, len(flows))
	for _, f := range flows {
		flowIDs = append(flowIDs, f.ID)
	}
	stepRows, err := r.entClient.Client().ApprovalFlowStep.Query().
		Where(approvalflowstep.FlowIDIn(flowIDs...)).
		Order(ent.Asc(approvalflowstep.FieldSeq)).
		All(ctx)
	if err != nil {
		r.log.Errorf("list approval flow steps failed: %s", err.Error())
		return nil, approvalV1.ErrorInternalServerError("list approval flow steps failed")
	}
	stepsByFlow := map[uint32][]*ent.ApprovalFlowStep{}
	for _, st := range stepRows {
		if st.FlowID == nil {
			continue
		}
		stepsByFlow[*st.FlowID] = append(stepsByFlow[*st.FlowID], st)
	}

	items := make([]*approvalV1.ApprovalFlow, 0, len(flows))
	for _, f := range flows {
		items = append(items, r.toFlowDTO(f, stepsByFlow[f.ID]))
	}
	return &approvalV1.ListApprovalFlowResponse{Total: uint64(len(items)), Items: items}, nil
}

// Get Flow details (including step definitions).
func (r *ApprovalFlowRepo) Get(ctx context.Context, id uint32) (*approvalV1.ApprovalFlow, error) {
	flow, err := r.entClient.Client().ApprovalFlow.Query().
		Where(approvalflow.IDEQ(id)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, approvalV1.ErrorNotFound("approval flow not found")
		}
		r.log.Errorf("get approval flow failed: %s", err.Error())
		return nil, approvalV1.ErrorInternalServerError("get approval flow failed")
	}
	steps, err := r.entClient.Client().ApprovalFlowStep.Query().
		Where(approvalflowstep.FlowIDEQ(id)).
		Order(ent.Asc(approvalflowstep.FieldSeq)).
		All(ctx)
	if err != nil {
		return nil, approvalV1.ErrorInternalServerError("get approval flow steps failed")
	}
	return r.toFlowDTO(flow, steps), nil
}

// ExistsActiveByBizType Check whether another active flow already exists for the same tenant and business type.
func (r *ApprovalFlowRepo) ExistsActiveByBizType(
	ctx context.Context,
	bizType string,
	excludeFlowID uint32,
) (bool, error) {
	tid, _ := maybeTenantFromViewer(ctx)
	q := r.entClient.Client().ApprovalFlow.Query().
		Where(
			approvalflow.TenantIDEQ(tid),
			approvalflow.BizTypeEQ(bizType),
		)
	if excludeFlowID != 0 {
		q = q.Where(approvalflow.IDNEQ(excludeFlowID))
	}
	return q.Exist(ctx)
}

// Create Create a flow + step definitions (single transaction).
func (r *ApprovalFlowRepo) Create(ctx context.Context, data *approvalV1.ApprovalFlow) error {
	tid, _ := maybeTenantFromViewer(ctx)

	tx, err := r.entClient.Client().Tx(ctx)
	if err != nil {
		return approvalV1.ErrorInternalServerError("start transaction failed")
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
			return
		}
		err = tx.Commit()
	}()

	flow, err := tx.ApprovalFlow.Create().
		SetTenantID(tid).
		SetNillableBizType(data.BizType).
		SetNillableName(data.Name).
		SetStatus(approvalflow.StatusOn).
		SetNillableRemark(data.Remark).
		SetCreatedAt(time.Now()).
		Save(ctx)
	if err != nil {
		r.log.Errorf("insert approval flow failed: %s", err.Error())
		return approvalV1.ErrorInternalServerError("insert approval flow failed")
	}
	if err = r.replaceStepsTx(ctx, tx, tid, flow.ID, data.GetSteps()); err != nil {
		return err
	}
	return nil
}

// Update Update a flow and replace its steps as a whole (single transaction).
func (r *ApprovalFlowRepo) Update(ctx context.Context, data *approvalV1.ApprovalFlow) error {
	tid, _ := maybeTenantFromViewer(ctx)

	tx, err := r.entClient.Client().Tx(ctx)
	if err != nil {
		return approvalV1.ErrorInternalServerError("start transaction failed")
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
			return
		}
		err = tx.Commit()
	}()

	builder := tx.ApprovalFlow.UpdateOneID(data.GetId()).
		SetNillableBizType(data.BizType).
		SetNillableName(data.Name).
		SetNillableRemark(data.Remark).
		SetUpdatedAt(time.Now())
	if data.Status != nil {
		builder.SetStatus(*r.flowStatusToEntity(*data.Status))
	}
	if _, err = builder.Save(ctx); err != nil {
		r.log.Errorf("update approval flow failed: %s", err.Error())
		return approvalV1.ErrorInternalServerError("update approval flow failed")
	}

	// Replace steps as a whole: delete the old ones and insert new ones.
	if _, err = tx.ApprovalFlowStep.Delete().
		Where(approvalflowstep.FlowIDEQ(data.GetId())).
		Exec(ctx); err != nil {
		r.log.Errorf("replace approval flow steps failed: %s", err.Error())
		return approvalV1.ErrorInternalServerError("replace approval flow steps failed")
	}
	if err = r.replaceStepsTx(ctx, tx, tid, data.GetId(), data.GetSteps()); err != nil {
		return err
	}
	return nil
}

func (r *ApprovalFlowRepo) flowStatusToEntity(s string) *approvalflow.Status {
	switch s {
	case "OFF":
		v := approvalflow.StatusOff
		return &v
	default:
		v := approvalflow.StatusOn
		return &v
	}
}

func (r *ApprovalFlowRepo) replaceStepsTx(
	ctx context.Context,
	tx *ent.Tx,
	tenantID uint32,
	flowID uint32,
	steps []*approvalV1.ApprovalFlowStep,
) error {
	if len(steps) == 0 {
		return approvalV1.ErrorBadRequest("approval flow requires at least one step")
	}
	for i, st := range steps {
		if st == nil || st.GetRoleCode() == "" {
			return approvalV1.ErrorBadRequest("approval flow step requires role_code")
		}
		name := st.GetName()
		if name == "" {
			name = "Level " + strconv.Itoa(i+1)
		}
		if _, err := tx.ApprovalFlowStep.Create().
			SetTenantID(tenantID).
			SetFlowID(flowID).
			SetSeq(uint32(i + 1)).
			SetName(name).
			SetRoleCode(st.GetRoleCode()).
			SetCreatedAt(time.Now()).
			Save(ctx); err != nil {
			r.log.Errorf("insert approval flow step failed: %s", err.Error())
			return approvalV1.ErrorInternalServerError("insert approval flow step failed")
		}
	}
	return nil
}

// UserIDsByRole Get all user IDs holding the given role code (for notifying the next approval step).
func (r *ApprovalFlowRepo) UserIDsByRole(ctx context.Context, roleCode string) ([]uint32, error) {
	// Same as UserHoldsRole: the role catalog uses the system view.
	roleIDs, err := r.entClient.Client().Role.Query().
		Where(role.CodeEQ(roleCode)).
		IDs(appViewer.NewSystemViewerContext(ctx))
	if err != nil || len(roleIDs) == 0 {
		return nil, nil
	}
	ids, err := r.entClient.Client().UserRole.Query().
		Where(userrole.RoleIDIn(roleIDs...)).
		IDs(ctx)
	if err != nil {
		r.log.Errorf("query user ids by role failed: %s", err.Error())
		return nil, approvalV1.ErrorInternalServerError("query user ids by role failed")
	}
	return ids, nil
}

// Delete Delete a flow + its steps (hard delete with cascading).
func (r *ApprovalFlowRepo) Delete(ctx context.Context, id uint32) error {
	tx, err := r.entClient.Client().Tx(ctx)
	if err != nil {
		return approvalV1.ErrorInternalServerError("start transaction failed")
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
			return
		}
		err = tx.Commit()
	}()

	if _, err = tx.ApprovalFlowStep.Delete().
		Where(approvalflowstep.FlowIDEQ(id)).
		Exec(ctx); err != nil {
		return approvalV1.ErrorInternalServerError("delete approval flow steps failed")
	}
	if _, err = tx.ApprovalFlow.Delete().Where(approvalflow.IDEQ(id)).Exec(ctx); err != nil {
		r.log.Errorf("delete approval flow failed: %s", err.Error())
		return approvalV1.ErrorInternalServerError("delete approval flow failed")
	}
	return nil
}

// UserHoldsRole Whether a user holds the given role code (sys_roles.code global catalog x
// sys_user_roles user assignments). Used for validating approver roles at each step.
func (r *ApprovalFlowRepo) UserHoldsRole(ctx context.Context, userID uint32, roleCode string) (bool, error) {
	// The role catalog is a platform-level global table (tenant_id=0); a direct query in a tenant context would be
	// filtered by TenantPrivacy into an empty set - switch to the system view (mirroring permission_repo).
	roleIDs, err := r.entClient.Client().Role.Query().
		Where(role.CodeEQ(roleCode)).
		IDs(appViewer.NewSystemViewerContext(ctx))
	if err != nil || len(roleIDs) == 0 {
		return false, nil
	}
	count, err := r.entClient.Client().UserRole.Query().
		Where(
			userrole.UserIDEQ(userID),
			userrole.RoleIDIn(roleIDs...),
		).
		Count(ctx)
	if err != nil {
		r.log.Errorf("query user role failed: %s", err.Error())
		return false, approvalV1.ErrorInternalServerError("query user role failed")
	}
	return count > 0, nil
}
