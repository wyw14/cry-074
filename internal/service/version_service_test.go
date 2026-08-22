package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/wyw14/cry-074/internal/application"
	"github.com/wyw14/cry-074/internal/domain"
)

func TestVersionRestorePreservesIdentityAndWritesAudit(t *testing.T) {
	env := newTestEnvironment()
	campaign := createCampaign(t, env, "restore-version", []domain.ChannelSpec{webChannel()})
	snapshot, err := env.versions.Capture(context.Background(), operation(operator(), "capture-version"), campaign.ID, "编辑前快照")
	if err != nil {
		t.Fatalf("capture snapshot: %v", err)
	}
	window := domain.TimeWindow{StartsAt: campaign.Window.StartsAt.Add(24 * time.Hour), EndsAt: campaign.Window.EndsAt.Add(24 * time.Hour)}
	updated, err := env.campaigns.UpdateWindow(context.Background(), operation(operator(), "change-window"), campaign.ID, campaign.Revision, window)
	if err != nil {
		t.Fatalf("update window: %v", err)
	}
	restored, err := env.versions.Restore(context.Background(), operation(admin(), "restore-version"), campaign.ID, snapshot.ID, updated.Revision, "恢复误改窗口")
	if err != nil {
		t.Fatalf("restore version: %v", err)
	}
	if restored.ID != campaign.ID || !restored.Window.StartsAt.Equal(campaign.Window.StartsAt) || restored.Revision != updated.Revision+1 {
		t.Fatalf("unexpected restored campaign: %#v", restored)
	}
	audit, err := env.versions.Audit(context.Background(), campaign.ID, application.PageRequest{Page: 1, PageSize: 20})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, event := range audit.Items {
		if event.Action == "version.restored" {
			found = true
		}
	}
	if !found {
		t.Fatalf("restore audit missing: %#v", audit.Items)
	}
}

func TestVersionRestoreRejectsCrossCampaignSnapshot(t *testing.T) {
	env := newTestEnvironment()
	alpha := createCampaign(t, env, "restore-cross-alpha", []domain.ChannelSpec{webChannel()})
	beta := createCampaign(t, env, "restore-cross-beta", []domain.ChannelSpec{webChannel()})
	betaSnapshot, err := env.versions.Capture(context.Background(), operation(operator(), "capture-beta"), beta.ID, "乙专题编辑前快照")
	if err != nil {
		t.Fatalf("capture beta snapshot: %v", err)
	}
	restored, err := env.versions.Restore(context.Background(), operation(admin(), "restore-cross"), alpha.ID, betaSnapshot.ID, alpha.Revision, "恢复乙专题快照到甲专题")
	if err == nil {
		t.Fatalf("cross-campaign restore unexpectedly succeeded, leaked beta content into alpha: %#v", restored)
	}
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected NOT_FOUND for foreign snapshot, got %v", err)
	}
	current, err := env.campaigns.Get(context.Background(), alpha.ID)
	if err != nil {
		t.Fatalf("reload alpha: %v", err)
	}
	if current.Revision != alpha.Revision || current.Name != alpha.Name || current.Window.StartsAt != alpha.Window.StartsAt {
		t.Fatalf("alpha campaign mutated by rejected restore: %#v", current)
	}
	audit, err := env.versions.Audit(context.Background(), alpha.ID, application.PageRequest{Page: 1, PageSize: 20})
	if err != nil {
		t.Fatal(err)
	}
	for _, event := range audit.Items {
		if event.Action == "version.restored" {
			t.Fatalf("audit recorded a restore for alpha after rejected cross-campaign attempt: %#v", event)
		}
	}
}
