package service_test

import (
	"context"
	"testing"

	"github.com/wyw14/cry-074/internal/domain"
)

func TestReviewFinalizeCreatesVersionSnapshot(t *testing.T) {
	env := newTestEnvironment()
	campaign := createCampaign(t, env, "review-finalize", []domain.ChannelSpec{webChannel()})
	submitted, err := env.reviews.Transition(context.Background(), operation(operator(), "submit-review"), campaign.ID, campaign.Revision, domain.ReviewSubmit, "")
	if err != nil {
		t.Fatalf("submit review: %v", err)
	}
	finalized, err := env.reviews.Transition(context.Background(), operation(reviewer(), "finalize-review"), campaign.ID, submitted.Revision, domain.ReviewFinalize, "")
	if err != nil {
		t.Fatalf("finalize review: %v", err)
	}
	if finalized.ToState != domain.CampaignFinalized {
		t.Fatalf("unexpected decision: %#v", finalized)
	}
	snapshots, err := env.versions.List(context.Background(), campaign.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshots) != 1 || snapshots[0].Checksum == "" {
		t.Fatalf("missing finalized snapshot: %#v", snapshots)
	}
}
