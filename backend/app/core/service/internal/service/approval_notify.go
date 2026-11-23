package service

import (
	"context"
	"fmt"

	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data"

	approvalV1 "github.com/Mikdad-Force/Ghost/api/gen/go/approval/service/v1"
	internalMessageV1 "github.com/Mikdad-Force/Ghost/api/gen/go/internal_message/service/v1"
)

// approvalNotifier in-app message notification for approval events (notify the applicant when resolved).
// notification failures are only logged — notification is a best-effort auxiliary channel and does not block the main approval flow.
type approvalNotifier struct {
	messageRepo   *data.InternalMessageRepo
	recipientRepo *data.InternalMessageRecipientRepo
	log           interface {
		Errorf(format string, args ...any)
	}
}

// notifyResolved resolution notice: title includes the result and business type, recipient = applicant.
func (n *approvalNotifier) notifyResolved(ctx context.Context, approval *approvalV1.ApprovalRequest, approved bool) error {
	if n == nil || approval.GetApplicantId() == 0 {
		return nil
	}

	result := "Rejected"
	if approved {
		result = "Approved"
	}

	msg, err := n.messageRepo.Create(ctx, &internalMessageV1.CreateInternalMessageRequest{
		Data: &internalMessageV1.InternalMessage{
			Title:   strPtr(fmt.Sprintf("Approval %s: %s", result, approval.GetTitle())),
			Content: strPtr(fmt.Sprintf("Your approval request (%s / %s) %s.", approval.GetBizType(), approval.GetBizRef(), result)),
			Status:  internalMessageV1.InternalMessage_PUBLISHED.Enum(),
			Type:    internalMessageV1.InternalMessage_NOTIFICATION.Enum(),
		},
	})
	if err != nil {
		return err
	}

	_, err = n.recipientRepo.Create(ctx, &internalMessageV1.InternalMessageRecipient{
		MessageId:       msg.Id,
		RecipientUserId: approval.ApplicantId,
	})
	return err
}

// notifyStepApprovers multi-level approval step notice: inform the next-level candidate approvers (users holding
// role_code) have a pending task. The applicant is excluded from recipients (self-approval is already blocked).
func (n *approvalNotifier) notifyStepApprovers(
	ctx context.Context,
	approval *approvalV1.ApprovalRequest,
	step, total uint32,
	userIDs []uint32,
) error {
	if n == nil || len(userIDs) == 0 {
		return nil
	}

	msg, err := n.messageRepo.Create(ctx, &internalMessageV1.CreateInternalMessageRequest{
		Data: &internalMessageV1.InternalMessage{
			Title:   strPtr(fmt.Sprintf("Pending approval (level %d/%d): %s", step, total, approval.GetTitle())),
			Content: strPtr(fmt.Sprintf("Multi-level approval has reached your level (%s / %s); please handle it in the Approval Center.", approval.GetBizType(), approval.GetBizRef())),
			Status:  internalMessageV1.InternalMessage_PUBLISHED.Enum(),
			Type:    internalMessageV1.InternalMessage_NOTIFICATION.Enum(),
		},
	})
	if err != nil {
		return err
	}

	for _, uid := range userIDs {
		if uid == approval.GetApplicantId() {
			continue
		}
		if _, err := n.recipientRepo.Create(ctx, &internalMessageV1.InternalMessageRecipient{
			MessageId:       msg.Id,
			RecipientUserId: &uid,
		}); err != nil {
			return err
		}
	}
	return nil
}


// strPtr convert a string to a pointer (for message construction).
func strPtr(s string) *string { return &s }
