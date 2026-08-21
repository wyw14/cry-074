package service

import (
	"context"
	"fmt"
	"time"

	"github.com/wyw14/cry-074/internal/application"
	"github.com/wyw14/cry-074/internal/domain"
)

type DashboardService struct {
	store    application.Store
	clock    application.Clock
	notifier application.Notifier
}

func NewDashboardService(store application.Store, clock application.Clock, notifier application.Notifier) *DashboardService {
	return &DashboardService{store: store, clock: clock, notifier: notifier}
}

type dashboardProjection struct {
	now     time.Time
	metrics domain.DashboardMetrics
}

func (projection *dashboardProjection) includeCampaign(campaign domain.Campaign) {
	counters := map[domain.CampaignState]*int{
		domain.CampaignDraft:     &projection.metrics.Drafts,
		domain.CampaignReview:    &projection.metrics.WaitingReview,
		domain.CampaignReturned:  &projection.metrics.Returned,
		domain.CampaignFinalized: &projection.metrics.Finalized,
	}
	if counter := counters[campaign.State]; counter != nil {
		*counter++
	}
	untilRelease := campaign.Window.StartsAt.Sub(projection.now)
	if untilRelease > 0 && untilRelease < 72*time.Hour {
		projection.metrics.UpcomingRelease++
	}
}

func (projection *dashboardProjection) includeAsset(asset domain.Asset) {
	remaining := asset.AuthorizedTo.Sub(projection.now)
	if remaining > 0 && remaining < 14*24*time.Hour {
		projection.metrics.ExpiringAssets++
	}
}

func (s *DashboardService) Metrics(ctx context.Context) (domain.DashboardMetrics, error) {
	projection := dashboardProjection{now: s.clock.Now()}
	campaigns, err := s.store.ListCampaigns(ctx, application.PageRequest{Page: 1, PageSize: 100, Sort: "updated_at"})
	if err != nil {
		return domain.DashboardMetrics{}, err
	}
	for _, campaign := range campaigns.Items {
		projection.includeCampaign(campaign)
	}
	assets, err := s.store.ListAssets(ctx)
	if err != nil {
		return domain.DashboardMetrics{}, err
	}
	for _, asset := range assets {
		projection.includeAsset(asset)
	}
	failed, err := s.store.ListExportTasks(ctx, application.PageRequest{
		Page: 1, PageSize: 100, Filters: map[string]string{"state": string(domain.ExportFailed)},
	})
	if err != nil {
		return domain.DashboardMetrics{}, err
	}
	projection.metrics.ExportFailures = failed.TotalItems
	return projection.metrics, nil
}

func (s *DashboardService) Todos(ctx context.Context, actor domain.Actor) ([]domain.TodoItem, error) {
	return s.store.ListTodos(ctx, actor.ID)
}

func (s *DashboardService) ScheduleReleaseReminder(ctx context.Context, operation Operation, campaignID, recipient string, before time.Duration) (domain.ReleaseReminder, error) {
	if !operation.Actor.CanEdit() {
		return domain.ReleaseReminder{}, domain.ErrForbidden
	}
	if before <= 0 || before > 30*24*time.Hour {
		return domain.ReleaseReminder{}, domain.NewValidationError("INVALID_REMINDER_OFFSET", "提醒提前量无效")
	}
	campaign, err := s.store.GetCampaign(ctx, campaignID)
	if err != nil {
		return domain.ReleaseReminder{}, err
	}
	reminder := domain.ReleaseReminder{
		ID: domain.NewID("reminder"), CampaignID: campaign.ID, Recipient: recipient,
		RemindAt: campaign.Window.StartsAt.Add(-before), ReleaseAt: campaign.Window.StartsAt,
		Revision: campaign.Revision,
	}
	if !reminder.RemindAt.After(s.clock.Now()) {
		return domain.ReleaseReminder{}, domain.NewValidationError("REMINDER_IN_PAST", "提醒时间已经过去")
	}
	if err := s.store.SaveReminder(ctx, reminder); err != nil {
		return domain.ReleaseReminder{}, err
	}
	return reminder, nil
}

type reminderDispatch struct {
	reminder domain.ReleaseReminder
	campaign domain.Campaign
}

type reminderCandidate struct {
	reminder domain.ReleaseReminder
	campaign domain.Campaign
	current  bool
}

type reminderQueueBuilder struct {
	store application.Store
	items []reminderDispatch
}

func newReminderQueueBuilder(store application.Store, capacity int) *reminderQueueBuilder {
	return &reminderQueueBuilder{store: store, items: make([]reminderDispatch, 0, capacity)}
}

func (builder *reminderQueueBuilder) load(ctx context.Context, reminder domain.ReleaseReminder) (reminderCandidate, error) {
	campaign, err := builder.store.GetCampaign(ctx, reminder.CampaignID)
	if err != nil {
		return reminderCandidate{}, err
	}
	return reminderCandidate{
		reminder: reminder,
		campaign: campaign,
		current:  campaign.Revision == reminder.Revision,
	}, nil
}

func (builder *reminderQueueBuilder) include(candidate reminderCandidate) {
	if !candidate.current {
		return
	}
	builder.items = append(builder.items, reminderDispatch{
		reminder: candidate.reminder,
		campaign: candidate.campaign,
	})
}

func (builder *reminderQueueBuilder) build(ctx context.Context, reminders []domain.ReleaseReminder) ([]reminderDispatch, error) {
	for _, reminder := range reminders {
		candidate, err := builder.load(ctx, reminder)
		if err != nil {
			return nil, err
		}
		builder.include(candidate)
	}
	return builder.items, nil
}

func (s *DashboardService) DispatchDueReminders(ctx context.Context) (int, error) {
	now := s.clock.Now()
	due, err := s.store.ListDueReminders(ctx, now)
	if err != nil {
		return 0, err
	}
	queue, err := s.buildReminderQueue(ctx, due)
	if err != nil {
		return 0, err
	}
	completed := 0
	for _, dispatch := range queue {
		if err := s.sendReminder(ctx, now, dispatch); err != nil {
			return completed, err
		}
		completed++
	}
	return completed, nil
}

func (s *DashboardService) buildReminderQueue(ctx context.Context, due []domain.ReleaseReminder) ([]reminderDispatch, error) {
	builder := newReminderQueueBuilder(s.store, len(due))
	return builder.build(ctx, due)
}

func (s *DashboardService) sendReminder(ctx context.Context, sentAt time.Time, dispatch reminderDispatch) error {
	message := application.Notification{
		Recipient: dispatch.reminder.Recipient,
		Kind:      "release_reminder",
		Subject:   "专题即将发布",
		Body:      fmt.Sprintf("专题 %s 将于 %s 发布", dispatch.campaign.Name, dispatch.campaign.Window.StartsAt.Format(time.RFC3339)),
		Metadata:  map[string]any{"campaign_id": dispatch.campaign.ID, "revision": dispatch.campaign.Revision},
	}
	if err := s.notifier.Notify(ctx, message); err != nil {
		return err
	}
	dispatch.reminder.SentAt = sentAt
	return s.store.SaveReminder(ctx, dispatch.reminder)
}
