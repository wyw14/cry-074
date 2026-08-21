package service_test

import (
	"context"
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
