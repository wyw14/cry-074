package domain

import (
	"fmt"
	"strings"
	"time"
)

type ReviewAction string

const (
	ReviewSubmit   ReviewAction = "submit"
	ReviewReturn   ReviewAction = "return"
	ReviewFinalize ReviewAction = "finalize"
	ReviewWithdraw ReviewAction = "withdraw"
	ReviewArchive  ReviewAction = "archive"
)

type ReviewDecision struct {
	ID           string        `json:"id"`
	CampaignID   string        `json:"campaign_id"`
	Action       ReviewAction  `json:"action"`
	FromState    CampaignState `json:"from_state"`
	ToState      CampaignState `json:"to_state"`
	ActorID      string        `json:"actor_id"`
	Comment      string        `json:"comment"`
	Revision     int64         `json:"revision"`
	CreatedAt    time.Time     `json:"created_at"`
	BlockingCode string        `json:"blocking_code,omitempty"`
}

func NextCampaignState(current CampaignState, action ReviewAction) (CampaignState, error) {
	transitions := map[CampaignState]map[ReviewAction]CampaignState{
		CampaignDraft: {
			ReviewSubmit:  CampaignReview,
			ReviewArchive: CampaignArchived,
		},
		CampaignReturned: {
			ReviewSubmit:  CampaignReview,
			ReviewArchive: CampaignArchived,
		},
		CampaignReview: {
			ReviewReturn:   CampaignReturned,
			ReviewFinalize: CampaignFinalized,
			ReviewWithdraw: CampaignWithdrawn,
		},
		CampaignWithdrawn: {
			ReviewSubmit:  CampaignReview,
			ReviewArchive: CampaignArchived,
		},
		CampaignFinalized: {
			ReviewWithdraw: CampaignWithdrawn,
			ReviewArchive:  CampaignArchived,
		},
	}
	if next, ok := transitions[current][action]; ok {
		return next, nil
	}
	return current, fmt.Errorf("%w: %s cannot %s", ErrInvalidTransition, current, action)
}

func ValidateReviewPermission(actor Actor, action ReviewAction) error {
	switch action {
	case ReviewSubmit, ReviewWithdraw:
		if actor.CanEdit() {
			return nil
		}
	case ReviewReturn, ReviewFinalize:
		if actor.CanReview() {
			return nil
		}
	case ReviewArchive:
		if actor.CanAdminister() {
			return nil
		}
	}
	return fmt.Errorf("%w: role %s cannot %s", ErrForbidden, actor.Role, action)
}

func ValidateReviewComment(action ReviewAction, comment string) error {
	comment = strings.TrimSpace(comment)
	if (action == ReviewReturn || action == ReviewWithdraw) && len([]rune(comment)) < 4 {
		return NewValidationError("REVIEW_COMMENT_REQUIRED", "退回或撤回必须填写明确原因", FieldViolation{Field: "comment", Message: "至少 4 个字符"})
	}
	return nil
}
