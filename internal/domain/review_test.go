package domain_test

import (
	"errors"
	"testing"

	"github.com/wyw14/cry-074/internal/domain"
)

func TestReviewStateMachineRejectsFinalizedResubmit(t *testing.T) {
	_, err := domain.NextCampaignState(domain.CampaignFinalized, domain.ReviewSubmit)
	if !errors.Is(err, domain.ErrInvalidTransition) {
		t.Fatalf("expected invalid transition, got %v", err)
	}
}

func TestReviewPermissionsSeparateEditorAndReviewer(t *testing.T) {
	editor := domain.Actor{ID: "editor", Role: domain.RoleOperator}
	if err := domain.ValidateReviewPermission(editor, domain.ReviewSubmit); err != nil {
		t.Fatalf("editor should submit: %v", err)
	}
	if err := domain.ValidateReviewPermission(editor, domain.ReviewFinalize); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("editor should not finalize: %v", err)
	}
}
