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

func TestCampaignDeriveVersionReissuesDraftIdentityAndLineage(t *testing.T) {
	env := newTestEnvironment()
	parent := createCampaign(t, env, "lineage-parent", []domain.ChannelSpec{webChannel()})

	// Seed an editable parent with two concrete drafts carrying their own identity.
	// PatchDraft advances the campaign revision; the draft revision it returns is
	// independent, so read the live campaign revision back before the next call.
	parentDesktop, err := env.content.PatchDraft(context.Background(), operation(operator(), "seed-desktop"), parent.ID, "web", "desktop", parent.Revision,
		domain.ContentPatch{CopyFields: map[string]string{"headline": "父版主标题"}, AssetBindings: map[string]string{"hero": "asset-parent-hero"}})
	if err != nil {
		t.Fatalf("seed desktop draft: %v", err)
	}
	current, err := env.store.GetCampaign(context.Background(), parent.ID)
	if err != nil {
		t.Fatalf("reload after desktop patch: %v", err)
	}
	parentMobile, err := env.content.PatchDraft(context.Background(), operation(operator(), "seed-mobile"), parent.ID, "web", "mobile", current.Revision,
		domain.ContentPatch{CopyFields: map[string]string{"headline": "父版移动标题"}})
	if err != nil {
		t.Fatalf("seed mobile draft: %v", err)
	}
	current, err = env.store.GetCampaign(context.Background(), parent.ID)
	if err != nil {
		t.Fatalf("reload after mobile patch: %v", err)
	}

	// Finalize the parent so a new version may be derived from it.
	decision, err := env.reviews.Transition(context.Background(), operation(operator(), "submit"), parent.ID, current.Revision, domain.ReviewSubmit, "")
	if err != nil {
		t.Fatalf("submit: %v", err)
	}
	_, err = env.reviews.Transition(context.Background(), operation(reviewer(), "finalize"), parent.ID, decision.Revision, domain.ReviewFinalize, "")
	if err != nil {
		t.Fatalf("finalize: %v", err)
	}

	derived, err := env.campaigns.DeriveVersion(context.Background(), operation(operator(), "derive"), parent.ID, "lineage-v2", "活动第二版", "derive-key")
	if err != nil {
		t.Fatalf("derive: %v", err)
	}

	for _, key := range []string{"web:desktop", "web:mobile"} {
		derivedDraft, ok := derived.Variants[key]
		if !ok {
			t.Fatalf("derived campaign missing draft %s: %#v", key, derived.Variants)
		}
		if derivedDraft.ID == "" {
			t.Fatalf("derived draft %s has no identity", key)
		}
		// New draft identity must not collide with the parent's draft identity.
		if derivedDraft.ID == parentDesktop.ID || derivedDraft.ID == parentMobile.ID {
			t.Fatalf("derived draft %s reused parent draft id %s", key, derivedDraft.ID)
		}
		// The derived draft must belong to the new campaign, not the parent.
		if derivedDraft.CampaignID != derived.ID {
			t.Fatalf("derived draft %s still bound to parent campaign %s", key, derivedDraft.CampaignID)
		}
		// Draft revision must restart at 1 for the new version.
		if derivedDraft.Revision != 1 {
			t.Fatalf("derived draft %s revision %d not restarted to 1", key, derivedDraft.Revision)
		}
		// Lineage: each derived draft must point back at the parent draft it copied from.
		var expectedParentID string
		switch key {
		case "web:desktop":
			expectedParentID = parentDesktop.ID
		case "web:mobile":
			expectedParentID = parentMobile.ID
		}
		if derivedDraft.BasedOnDraftID != expectedParentID {
			t.Fatalf("derived draft %s lineage %s want %s", key, derivedDraft.BasedOnDraftID, expectedParentID)
		}
	}

	// Content must still be carried across — the desktop headline survives derivation.
	if got := derived.Variants["web:desktop"].CopyFields["headline"]; got != "父版主标题" {
		t.Fatalf("derived desktop headline lost during derivation: %q", got)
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
