package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/wyw14/cry-074/internal/domain"
)

func TestReminderDispatchSkipsStaleCampaignRevision(t *testing.T) {
	env := newTestEnvironment()
	campaign := createCampaign(t, env, "reminder-stale", []domain.ChannelSpec{webChannel()})
	_, err := env.dashboard.ScheduleReleaseReminder(context.Background(), operation(operator(), "schedule-reminder"), campaign.ID, "operator-1", 12*time.Hour)
	if err != nil {
		t.Fatalf("schedule reminder: %v", err)
	}
	window := domain.TimeWindow{StartsAt: campaign.Window.StartsAt.Add(time.Hour), EndsAt: campaign.Window.EndsAt.Add(time.Hour)}
	if _, err := env.campaigns.UpdateWindow(context.Background(), operation(operator(), "move-window"), campaign.ID, campaign.Revision, window); err != nil {
		t.Fatalf("move window: %v", err)
	}
	env.clock.Set(campaign.Window.StartsAt.Add(-11 * time.Hour))
	count, err := env.dashboard.DispatchDueReminders(context.Background())
	if err != nil {
		t.Fatalf("dispatch reminders: %v", err)
	}
	if count != 0 || len(env.notifier.items) != 0 {
		t.Fatalf("stale reminder should not dispatch: count=%d notifications=%#v", count, env.notifier.items)
	}
}

func TestDashboardCountsCampaignStates(t *testing.T) {
	env := newTestEnvironment()
	createCampaign(t, env, "dashboard-draft", []domain.ChannelSpec{webChannel()})
	reviewCampaign := createCampaign(t, env, "dashboard-review", []domain.ChannelSpec{webChannel()})
	if _, err := env.reviews.Transition(context.Background(), operation(operator(), "submit-dashboard"), reviewCampaign.ID, reviewCampaign.Revision, domain.ReviewSubmit, ""); err != nil {
		t.Fatal(err)
	}
	metrics, err := env.dashboard.Metrics(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if metrics.Drafts != 1 || metrics.WaitingReview != 1 {
		t.Fatalf("unexpected metrics: %#v", metrics)
	}
}
