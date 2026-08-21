package service_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/wyw14/cry-074/internal/domain"
)

func TestCampaignDeriveVersionLeavesFinalizedParentImmutable(t *testing.T) {
	env := newTestEnvironment()
	parent := createCampaign(t, env, "launch-parent", []domain.ChannelSpec{webChannel()})
	decision, err := env.reviews.Transition(context.Background(), operation(operator(), "submit"), parent.ID, parent.Revision, domain.ReviewSubmit, "")
	if err != nil {
		t.Fatalf("submit: %v", err)
	}
	_, err = env.reviews.Transition(context.Background(), operation(reviewer(), "finalize"), parent.ID, decision.Revision, domain.ReviewFinalize, "")
	if err != nil {
		t.Fatalf("finalize: %v", err)
	}
	derived, err := env.campaigns.DeriveVersion(context.Background(), operation(operator(), "derive"), parent.ID, "launch-v2", "活动第二版", "derive-key")
	if err != nil {
		t.Fatalf("derive: %v", err)
	}
	if derived.ParentVersionID != parent.ID || derived.State != domain.CampaignDraft || derived.Revision != 1 {
		t.Fatalf("unexpected derived campaign: %#v", derived)
	}
	storedParent, err := env.campaigns.Get(context.Background(), parent.ID)
	if err != nil {
		t.Fatal(err)
	}
	if storedParent.State != domain.CampaignFinalized || storedParent.Code != parent.Code {
		t.Fatalf("parent changed: %#v", storedParent)
	}
}

func TestCampaignOptimisticRevisionAllowsOneConcurrentUpdate(t *testing.T) {
	env := newTestEnvironment()
	campaign := createCampaign(t, env, "concurrent-window", []domain.ChannelSpec{webChannel()})
	start := make(chan struct{})
	results := make(chan error, 2)
	var ready sync.WaitGroup
	ready.Add(2)
	for index := 0; index < 2; index++ {
		index := index
		go func() {
			ready.Done()
			<-start
			window := domain.TimeWindow{StartsAt: env.clock.Now().Add(time.Duration(index+48) * time.Hour), EndsAt: env.clock.Now().Add(time.Duration(index+96) * time.Hour)}
			_, err := env.campaigns.UpdateWindow(context.Background(), operation(operator(), "concurrent-update"), campaign.ID, campaign.Revision, window)
			results <- err
		}()
	}
	ready.Wait()
	close(start)
	successes, conflicts := 0, 0
	for range 2 {
		err := <-results
		if err == nil {
			successes++
		} else if errors.Is(err, domain.ErrRevisionConflict) {
			conflicts++
		} else {
			t.Fatalf("unexpected update error: %v", err)
		}
	}
	if successes != 1 || conflicts != 1 {
		t.Fatalf("expected one success and one conflict, got success=%d conflicts=%d", successes, conflicts)
	}
}
