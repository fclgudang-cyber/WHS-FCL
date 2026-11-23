package service

import (
	"context"

	"github.com/go-kratos/kratos/v2/log"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data"

	approvalV1 "github.com/Mikdad-Force/Ghost/api/gen/go/approval/service/v1"
)

// approvalViewerUserID extract the caller's user ID from the viewer context (same semantics as the data layer's
// viewerUserIDFromContext; the service layer reads the viewer package directly).
func approvalViewerUserID(ctx context.Context) (uint32, bool) {
	vc, exist := viewer.FromContext(ctx)
	if !exist || vc == nil {
		return 0, false
	}
	uid := vc.UserID()
	if uid == 0 {
		return 0, false
	}
	return uint32(uid), true
}

// ApprovalRequestService approval request service
type ApprovalRequestService struct {
	approvalV1.UnimplementedApprovalRequestServiceServer

	log *log.Helper

	approvalRequestRepo *data.ApprovalRequestRepo

	// multi-level approval: flow template repository (step-role validation + snapshot at creation)
	approvalFlowRepo *data.ApprovalFlowRepo

	// in-app notification on resolution (to the applicant).
	notifier *approvalNotifier
}

func NewApprovalRequestService(
	ctx *bootstrap.Context,
	approvalRequestRepo *data.ApprovalRequestRepo,
	approvalFlowRepo *data.ApprovalFlowRepo,
	messageRepo *data.InternalMessageRepo,
	recipientRepo *data.InternalMessageRecipientRepo,
) *ApprovalRequestService {
	l := ctx.NewLoggerHelper("approval_request/service/core-service")
	svc := &ApprovalRequestService{
		log:                 l,
		approvalRequestRepo: approvalRequestRepo,
		approvalFlowRepo:    approvalFlowRepo,
		notifier: &approvalNotifier{
			messageRepo:   messageRepo,
			recipientRepo: recipientRepo,
			log:           l,
		},
	}

	return svc
}

func (s *ApprovalRequestService) List(ctx context.Context, req *paginationV1.PagingRequest) (*approvalV1.ListApprovalRequestResponse, error) {
	return s.approvalRequestRepo.List(ctx, req)
}

func (s *ApprovalRequestService) Count(ctx context.Context, req *paginationV1.PagingRequest) (*approvalV1.CountApprovalRequestResponse, error) {
	count, err := s.approvalRequestRepo.Count(ctx, nil)
	if err != nil {
		return nil, err
	}
	return &approvalV1.CountApprovalRequestResponse{Count: uint64(count)}, nil
}

func (s *ApprovalRequestService) Get(ctx context.Context, req *approvalV1.GetApprovalRequestRequest) (*approvalV1.ApprovalRequest, error) {
	return s.approvalRequestRepo.Get(ctx, req)
}

func (s *ApprovalRequestService) Create(ctx context.Context, req *approvalV1.CreateApprovalRequestRequest) (*emptypb.Empty, error) {
	if req == nil || req.Data == nil {
		return nil, approvalV1.ErrorBadRequest("invalid parameter")
	}

	// title and business type must be validated server-side to prevent empty values entering the approval flow
	if err := validateApprovalFields(req.Data); err != nil {
		return nil, err
	}

	// the multi-level approval snapshot is taken in one place at the repository layer (all business submission paths create the record directly through the repo),
	// no need to duplicate it here.
	if _, err := s.approvalRequestRepo.Create(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// validateApprovalFields validate required approval fields.
func validateApprovalFields(a *approvalV1.ApprovalRequest) error {
	if a == nil {
		return approvalV1.ErrorBadRequest("invalid parameter")
	}
	if a.GetTitle() == "" {
		return approvalV1.ErrorBadRequest("title is required")
	}
	if a.GetBizType() == "" {
		return approvalV1.ErrorBadRequest("biz_type is required")
	}
	return nil
}

func (s *ApprovalRequestService) Delete(ctx context.Context, req *approvalV1.DeleteApprovalRequestRequest) (*emptypb.Empty, error) {
	if req == nil {
		return nil, approvalV1.ErrorBadRequest("invalid request")
	}

	// Only cancelled requests can be deleted: terminal approval records are audit evidence and must not be erased afterwards.
	old, err := s.approvalRequestRepo.Get(ctx, &approvalV1.GetApprovalRequestRequest{
		QueryBy: &approvalV1.GetApprovalRequestRequest_Id{Id: req.GetId()},
	})
	if err != nil {
		return nil, err
	}
	if old.GetStatus() != approvalV1.ApprovalRequest_CANCELLED {
		return nil, approvalV1.ErrorConflict("only cancelled approval requests can be deleted")
	}

	if err := s.approvalRequestRepo.Delete(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// transition perform a state transition with state-machine validation: first read the current state and validate that from→to is legal,
// then let the repo perform a conditional update (only the from state can transition) to guarantee concurrency safety.
func (s *ApprovalRequestService) transition(
	ctx context.Context,
	id uint32,
	to approvalV1.ApprovalRequest_Status,
	comment *string,
) (*emptypb.Empty, error) {
	old, err := s.approvalRequestRepo.Get(ctx, &approvalV1.GetApprovalRequestRequest{
		QueryBy: &approvalV1.GetApprovalRequestRequest_Id{Id: id},
	})
	if err != nil {
		return nil, err
	}

	if !validateApprovalTransition(old.GetStatus(), to) {
		return nil, approvalV1.ErrorConflict("approval request is not pending")
	}

	// separation of duties: an applicant must not approve their own request (cancellation goes through Cancel and is not subject to this).
	if to == approvalV1.ApprovalRequest_APPROVED || to == approvalV1.ApprovalRequest_REJECTED {
		if caller, ok := approvalViewerUserID(ctx); ok && caller == old.GetApplicantId() {
			return nil, approvalV1.ErrorConflict("applicant cannot approve or reject their own request")
		}
	}

	// multi-level approval: non-final approval = step forward (stay PENDING, notify the next level), no
	// side-effect write-back; only final-level approval or rejection performs the terminal transition + business side effects.
	if to == approvalV1.ApprovalRequest_APPROVED && old.GetTotalSteps() > 1 {
		if err := s.advanceOrFinalize(ctx, old, comment); err != nil {
			return nil, err
		}
		return &emptypb.Empty{}, nil
	}

	// Business side effects first: approval results are dispatched by biz_type back-write (sales/purchase/payment/receipt/
	// replenishment). A business guard (self-approval/credit limit/state machine) rejection → the whole approval action fails,
	// the approval stays PENDING and can be retried — approval must be synonymous with the business taking effect.
	if serr := s.syncBusiness(ctx, old, to); serr != nil {
		return nil, serr
	}

	if _, err := s.approvalRequestRepo.TransitionStatus(ctx, id, old.GetStatus(), to, comment); err != nil {
		return nil, err
	}

	// notify the applicant on resolution (best effort).
	if nerr := s.notifier.notifyResolved(ctx, old, to == approvalV1.ApprovalRequest_APPROVED); nerr != nil {
		s.log.Errorf("notify approval resolved failed: %s", nerr.Error())
	}

	return &emptypb.Empty{}, nil
}

// advanceOrFinalize the approve action for multi-level approval: verify the current user holds the approval role for this level,
// non-final level → current_step+1, stay PENDING and notify the next-level candidate approvers;
// final level → settle to the APPROVED terminal state (business side effects and resolution notice are continued by the caller's transition).
func (s *ApprovalRequestService) advanceOrFinalize(
	ctx context.Context,
	old *approvalV1.ApprovalRequest,
	comment *string,
) error {
	current := old.GetCurrentStep()
	total := old.GetTotalSteps()

	// level-role check: only users holding this level's role_code may approve (applicant self-approval is already
	// pre-check in transition). If the flow or level definition is missing (deleted/modified) → fall back to a terminal state,
	// to avoid in-flight documents getting stuck.
	if old.GetFlowId() != 0 {
		roleCode, err := s.approvalFlowRepo.GetStepRole(ctx, old.GetFlowId(), current)
		if err != nil {
			return err
		}
		if roleCode != "" {
			caller, ok := approvalViewerUserID(ctx)
			if !ok {
				return approvalV1.ErrorBadRequest("caller context required")
			}
			holds, err := s.approvalFlowRepo.UserHoldsRole(ctx, caller, roleCode)
			if err != nil {
				return err
			}
			if !holds {
				return approvalV1.ErrorForbidden(
					"Level %d requires a user with role %s to approve", current, roleCode)
			}
		}
	}

	if current < total {
		// Step forward: atomic advancement (concurrency-safe), notify the next-level candidate approvers (best effort).
		if err := s.approvalRequestRepo.AdvanceStep(ctx, old.GetId(), current, current+1, comment); err != nil {
			return err
		}
		if roleCode, err := s.approvalFlowRepo.GetStepRole(ctx, old.GetFlowId(), current+1); err == nil && roleCode != "" {
			if userIDs, uerr := s.approvalFlowRepo.UserIDsByRole(ctx, roleCode); uerr == nil {
				if nerr := s.notifier.notifyStepApprovers(ctx, old, current+1, total, userIDs); nerr != nil {
					s.log.Errorf("notify next step approvers failed: %s", nerr.Error())
				}
			}
		}
		return nil
	}

	// Final-level approval: business side effects first (a guard rejection → error raised, step not advanced), then on success
	// settle to the APPROVED terminal state + resolution notice.
	if serr := s.syncBusiness(ctx, old, approvalV1.ApprovalRequest_APPROVED); serr != nil {
		return serr
	}
	if _, err := s.approvalRequestRepo.TransitionStatus(ctx, old.GetId(), old.GetStatus(), approvalV1.ApprovalRequest_APPROVED, comment); err != nil {
		return err
	}

	if nerr := s.notifier.notifyResolved(ctx, old, true); nerr != nil {
		s.log.Errorf("notify approval resolved failed: %s", nerr.Error())
	}
	return nil
}

// syncBusiness dispatch approval-result side effects by biz_type. The WMS currently has no business
// documents requiring approval side effects (the ERP purchase/sales/payment/receipt side effects have been removed); future WMS business (e.g. inventory
// adjustment approval, stocktake variance approval) just add a case in the switch.
func (s *ApprovalRequestService) syncBusiness(
	ctx context.Context,
	old *approvalV1.ApprovalRequest,
	to approvalV1.ApprovalRequest_Status,
) error {
	switch old.GetBizType() {
	}
	return nil
}

// Approve approve a request (only PENDING).
func (s *ApprovalRequestService) Approve(ctx context.Context, req *approvalV1.ApproveApprovalRequestRequest) (*emptypb.Empty, error) {
	if req == nil {
		return nil, approvalV1.ErrorBadRequest("invalid request")
	}
	return s.transition(ctx, req.GetId(), approvalV1.ApprovalRequest_APPROVED, req.Comment)
}

// Reject reject an approval request (only PENDING).
func (s *ApprovalRequestService) Reject(ctx context.Context, req *approvalV1.RejectApprovalRequestRequest) (*emptypb.Empty, error) {
	if req == nil {
		return nil, approvalV1.ErrorBadRequest("invalid request")
	}
	return s.transition(ctx, req.GetId(), approvalV1.ApprovalRequest_REJECTED, req.Comment)
}

// Cancel cancel an approval request (only PENDING and only by the applicant).
func (s *ApprovalRequestService) Cancel(ctx context.Context, req *approvalV1.CancelApprovalRequestRequest) (*emptypb.Empty, error) {
	if req == nil {
		return nil, approvalV1.ErrorBadRequest("invalid request")
	}

	old, err := s.approvalRequestRepo.Get(ctx, &approvalV1.GetApprovalRequestRequest{
		QueryBy: &approvalV1.GetApprovalRequestRequest_Id{Id: req.GetId()},
	})
	if err != nil {
		return nil, err
	}

	if !validateApprovalTransition(old.GetStatus(), approvalV1.ApprovalRequest_CANCELLED) {
		return nil, approvalV1.ErrorConflict("approval request is not pending")
	}

	// Only the applicant may cancel their own request
	callerUserID, hasUser := approvalViewerUserID(ctx)
	if !hasUser || callerUserID != old.GetApplicantId() {
		return nil, approvalV1.ErrorConflict("only the applicant can cancel this request")
	}

	if err := s.approvalRequestRepo.CancelAsApplicant(ctx, req.GetId(), callerUserID); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}
