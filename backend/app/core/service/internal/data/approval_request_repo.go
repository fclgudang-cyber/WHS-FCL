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
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/approvalflow"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/approvalflowstep"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/approvalrequest"
	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data/ent/predicate"

	approvalV1 "github.com/Mikdad-Force/Ghost/api/gen/go/approval/service/v1"
)

type ApprovalRequestRepo struct {
	entClient *entCrud.EntClient[*ent.Client]
	log       *log.Helper

	mapper          *mapper.CopierMapper[approvalV1.ApprovalRequest, ent.ApprovalRequest]
	statusConverter *mapper.EnumTypeConverter[approvalV1.ApprovalRequest_Status, approvalrequest.Status]

	repository *entCrud.Repository[
		ent.ApprovalRequestQuery, ent.ApprovalRequestSelect,
		ent.ApprovalRequestCreate, ent.ApprovalRequestCreateBulk,
		ent.ApprovalRequestUpdate, ent.ApprovalRequestUpdateOne,
		ent.ApprovalRequestDelete,
		predicate.ApprovalRequest,
		approvalV1.ApprovalRequest, ent.ApprovalRequest,
	]
}

func NewApprovalRequestRepo(ctx *bootstrap.Context, entClient *entCrud.EntClient[*ent.Client]) *ApprovalRequestRepo {
	repo := &ApprovalRequestRepo{
		log:           ctx.NewLoggerHelper("approval_request/repo/core-service"),
		entClient:     entClient,
	}

	repo.init()

	return repo
}

func (r *ApprovalRequestRepo) init() {
	r.mapper = mapper.NewCopierMapper[approvalV1.ApprovalRequest, ent.ApprovalRequest]()
	r.statusConverter = mapper.NewEnumTypeConverter[approvalV1.ApprovalRequest_Status, approvalrequest.Status](approvalV1.ApprovalRequest_Status_name, approvalV1.ApprovalRequest_Status_value)

	r.repository = entCrud.NewRepository[
		ent.ApprovalRequestQuery, ent.ApprovalRequestSelect,
		ent.ApprovalRequestCreate, ent.ApprovalRequestCreateBulk,
		ent.ApprovalRequestUpdate, ent.ApprovalRequestUpdateOne,
		ent.ApprovalRequestDelete,
		predicate.ApprovalRequest,
		approvalV1.ApprovalRequest, ent.ApprovalRequest,
	](r.mapper)

	r.mapper.AppendConverters(copierutil.NewTimeStringConverterPair())
	r.mapper.AppendConverters(copierutil.NewTimeTimestamppbConverterPair())

	r.mapper.AppendConverters(r.statusConverter.NewConverterPair())
}

func (r *ApprovalRequestRepo) Count(ctx context.Context, whereCond []func(s *sql.Selector)) (int, error) {
	builder := r.entClient.Client().ApprovalRequest.Query()
	if len(whereCond) != 0 {
		builder.Modify(whereCond...)
	}

	count, err := builder.Count(ctx)
	if err != nil {
		r.log.Errorf("query count failed: %s", err.Error())
		return 0, approvalV1.ErrorInternalServerError("query count failed")
	}

	return count, nil
}

func (r *ApprovalRequestRepo) List(ctx context.Context, req *paginationV1.PagingRequest) (*approvalV1.ListApprovalRequestResponse, error) {
	if req == nil {
		return nil, approvalV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().ApprovalRequest.Query()

	ret, err := r.repository.ListWithPaging(ctx, builder, builder.Clone(), req)
	if err != nil {
		return nil, err
	}
	if ret == nil {
		return &approvalV1.ListApprovalRequestResponse{Total: 0, Items: nil}, nil
	}

	return &approvalV1.ListApprovalRequestResponse{
		Total: ret.Total,
		Items: ret.Items,
	}, nil
}

func (r *ApprovalRequestRepo) IsExist(ctx context.Context, id uint32) (bool, error) {
	exist, err := r.entClient.Client().ApprovalRequest.Query().
		Where(approvalrequest.IDEQ(id)).
		Exist(ctx)
	if err != nil {
		r.log.Errorf("query exist failed: %s", err.Error())
		return false, approvalV1.ErrorInternalServerError("query exist failed")
	}
	return exist, nil
}

func (r *ApprovalRequestRepo) Get(ctx context.Context, req *approvalV1.GetApprovalRequestRequest) (*approvalV1.ApprovalRequest, error) {
	if req == nil {
		return nil, approvalV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().ApprovalRequest.Query()

	var whereCond []func(s *sql.Selector)
	switch req.QueryBy.(type) {
	default:
	case *approvalV1.GetApprovalRequestRequest_Id:
		whereCond = append(whereCond, approvalrequest.IDEQ(req.GetId()))
	}

	dto, err := r.repository.Get(ctx, builder, req.GetViewMask(), whereCond...)
	if err != nil {
		return nil, err
	}

	return dto, err
}

func (r *ApprovalRequestRepo) Create(ctx context.Context, req *approvalV1.CreateApprovalRequestRequest) (*approvalV1.ApprovalRequest, error) {
	if req == nil || req.Data == nil {
		return nil, approvalV1.ErrorBadRequest("invalid parameter")
	}

	// applicant is derived from the server-side viewer context; ignore the client-provided value
	applicantID := req.Data.ApplicantId
	if uid, hasUser := viewerUserIDFromContext(ctx); hasUser {
		applicantID = trans.Ptr(uid)
	}

	builder := r.entClient.Client().ApprovalRequest.Create().
		SetNillableTenantID(req.Data.TenantId).
		SetNillableTitle(req.Data.Title).
		SetNillableBizType(req.Data.BizType).
		SetNillableBizRef(req.Data.BizRef).
		SetNillableSummary(req.Data.Summary).
		// Status is forced to PENDING; ignore the client-provided value
		SetStatus(approvalrequest.StatusPending).
		SetNillableApplicantID(applicantID).
		SetNillableRemark(req.Data.Remark).
		SetNillableCreatedBy(req.Data.CreatedBy).
		SetCreatedAt(time.Now())

	// Multi-level approval snapshot: capture the active flow's step count by (tenant, biz_type) (in-flight requests are unaffected by
	// later flow edits). This is pushed down here rather than to the service layer because the submission paths for PO/SO/payments/receipts/
	// and replenishment all create orders directly through this repository - a single point covering all entry points. No flow -> 1/1.
	cur, total, flowID := r.snapshotFlowSteps(ctx, req.Data.GetBizType())
	builder = builder.
		SetCurrentStep(cur).
		SetTotalSteps(total).
		SetFlowID(flowID)

	if req.Data.Id != nil {
		builder.SetID(req.GetData().GetId())
	}

	t, err := builder.Save(ctx)
	if err != nil {
		r.log.Errorf("insert approval_request failed: %s", err.Error())
		return nil, approvalV1.ErrorInternalServerError("insert approval_request failed")
	}

	return r.mapper.ToDTO(t), nil
}

// snapshotFlowSteps Get a snapshot of the active flow's step count (current=1, total=N, flowID);
// returns 1/1/0 if no flow exists (traditional single-level approval).
func (r *ApprovalRequestRepo) snapshotFlowSteps(
	ctx context.Context,
	bizType string,
) (current, total, flowID uint32) {
	tid, _ := maybeTenantFromViewer(ctx)

	flow, err := r.entClient.Client().ApprovalFlow.Query().
		Where(
			approvalflow.TenantIDEQ(tid),
			approvalflow.BizTypeEQ(bizType),
			approvalflow.StatusEQ(approvalflow.StatusOn),
		).
		Only(ctx)
	if err != nil || flow == nil {
		return 1, 1, 0
	}
	stepCount, err := r.entClient.Client().ApprovalFlowStep.Query().
		Where(approvalflowstep.FlowIDEQ(flow.ID)).
		Count(ctx)
	if err != nil || stepCount == 0 {
		return 1, 1, 0
	}
	return 1, uint32(stepCount), flow.ID
}

// HasPendingByBizRef Check whether a pending approval exists for the given biz_ref (idempotency check for replenishment suggestions).
func (r *ApprovalRequestRepo) HasPendingByBizRef(ctx context.Context, bizRef string) (bool, error) {
	return r.entClient.Client().ApprovalRequest.Query().
		Where(approvalrequest.BizRefEQ(bizRef)).
		Where(approvalrequest.StatusEQ(approvalrequest.StatusPending)).
		Exist(ctx)
}


// TransitionStatus Atomic status transition: only update to `to` when the current status is `from`,
// also stamping the approver and approval comment. Zero affected rows means a concurrent change occurred; return Conflict.
func (r *ApprovalRequestRepo) TransitionStatus(
	ctx context.Context,
	id uint32,
	from, to approvalV1.ApprovalRequest_Status,
	comment *string,
) (*approvalV1.ApprovalRequest, error) {
	tid, hasTenant := maybeTenantFromViewer(ctx)
	callerUserID, hasUser := viewerUserIDFromContext(ctx)

	builder := r.entClient.Client().ApprovalRequest.Update().
		Where(approvalrequest.IDEQ(id)).
		Where(approvalrequest.StatusEQ(*r.statusConverter.ToEntity(trans.Ptr(from)))).
		SetStatus(*r.statusConverter.ToEntity(trans.Ptr(to))).
		SetUpdatedAt(time.Now())

	if hasTenant {
		builder.Where(approvalrequest.TenantIDEQ(tid))
	}
	if hasUser {
		// The approver is derived from the server-side viewer context
		builder.SetApproverID(callerUserID)
		builder.SetUpdatedBy(callerUserID)
	}
	if comment != nil {
		builder.SetNillableComment(comment)
	}

	n, err := builder.Save(ctx)
	if err != nil {
		r.log.Errorf("transition approval status failed: %s", err.Error())
		return nil, approvalV1.ErrorInternalServerError("transition approval status failed")
	}
	if n == 0 {
		return nil, approvalV1.ErrorConflict("approval request status changed concurrently")
	}

	return r.Get(ctx, &approvalV1.GetApprovalRequestRequest{
		QueryBy: &approvalV1.GetApprovalRequestRequest_Id{Id: id},
	})
}

// AdvanceStep Multi-level approval step advance: only advance to `to` when status is PENDING and current_step=from
// (status stays PENDING), stamping the approver. Zero rows -> 409 conflict.
func (r *ApprovalRequestRepo) AdvanceStep(
	ctx context.Context,
	id uint32,
	from, to uint32,
	comment *string,
) error {
	callerUserID, hasUser := viewerUserIDFromContext(ctx)

	builder := r.entClient.Client().ApprovalRequest.Update().
		Where(approvalrequest.IDEQ(id)).
		Where(approvalrequest.StatusEQ(approvalrequest.StatusPending)).
		Where(approvalrequest.CurrentStepEQ(from)).
		SetCurrentStep(to).
		SetUpdatedAt(time.Now())

	if hasUser {
		builder.SetApproverID(callerUserID)
		builder.SetUpdatedBy(callerUserID)
	}
	if comment != nil {
		builder.SetNillableComment(comment)
	}

	n, err := builder.Save(ctx)
	if err != nil {
		r.log.Errorf("advance approval step failed: %s", err.Error())
		return approvalV1.ErrorInternalServerError("advance approval step failed")
	}
	if n == 0 {
		return approvalV1.ErrorConflict("approval request step changed concurrently")
	}
	return nil
}

// PendingStepsByBizRef Get the step progress of the PENDING request for a biz_ref (guard for direct multi-level approval).
// Returns ok=false if there is no in-flight request.
func (r *ApprovalRequestRepo) PendingStepsByBizRef(
	ctx context.Context,
	bizRef string,
) (current, total uint32, ok bool, err error) {
	row, err := r.entClient.Client().ApprovalRequest.Query().
		Where(
			approvalrequest.BizRefEQ(bizRef),
			approvalrequest.StatusEQ(approvalrequest.StatusPending),
		).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return 0, 0, false, nil
		}
		r.log.Errorf("query pending approval by biz_ref failed: %s", err.Error())
		return 0, 0, false, approvalV1.ErrorInternalServerError("query pending approval failed")
	}
	cur, t := row.CurrentStep, row.TotalSteps
	if cur == nil {
		c := uint32(1)
		cur = &c
	}
	if t == nil {
		tt := uint32(1)
		t = &tt
	}
	return *cur, *t, true, nil
}

// CancelAsApplicant Cancel: only update to CANCELLED when status is PENDING and the applicant is the caller.
func (r *ApprovalRequestRepo) CancelAsApplicant(ctx context.Context, id uint32, applicantID uint32) error {
	tid, hasTenant := maybeTenantFromViewer(ctx)

	builder := r.entClient.Client().ApprovalRequest.Update().
		Where(approvalrequest.IDEQ(id)).
		Where(approvalrequest.StatusEQ(approvalrequest.StatusPending)).
		Where(approvalrequest.ApplicantIDEQ(applicantID)).
		SetStatus(approvalrequest.StatusCancelled).
		SetUpdatedBy(applicantID).
		SetUpdatedAt(time.Now())
	if hasTenant {
		builder.Where(approvalrequest.TenantIDEQ(tid))
	}

	n, err := builder.Save(ctx)
	if err != nil {
		r.log.Errorf("cancel approval failed: %s", err.Error())
		return approvalV1.ErrorInternalServerError("cancel approval failed")
	}
	if n == 0 {
		return approvalV1.ErrorConflict("approval request not pending or not owned by caller")
	}

	return nil
}

func (r *ApprovalRequestRepo) Delete(ctx context.Context, req *approvalV1.DeleteApprovalRequestRequest) error {
	if req == nil {
		return approvalV1.ErrorBadRequest("invalid parameter")
	}

	tid, hasTenant := maybeTenantFromViewer(ctx)
	delBuilder := r.entClient.Client().ApprovalRequest.Delete()
	delBuilder.Where(approvalrequest.IDEQ(req.GetId()))
	if hasTenant {
		delBuilder.Where(approvalrequest.TenantIDEQ(tid))
	}
	if _, err := delBuilder.Exec(ctx); err != nil {
		if ent.IsNotFound(err) {
			return approvalV1.ErrorNotFound("approval_request not found")
		}

		r.log.Errorf("delete one data failed: %s", err.Error())

		return approvalV1.ErrorInternalServerError("delete failed")
	}

	return nil
}
