package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/wyw14/cry-074/internal/application"
	"github.com/wyw14/cry-074/internal/domain"
	"github.com/wyw14/cry-074/internal/platform"
	"github.com/wyw14/cry-074/internal/repository/memory"
	"github.com/wyw14/cry-074/internal/service"
)

type notificationRecorder struct{ items []application.Notification }

func (r *notificationRecorder) Notify(_ context.Context, notification application.Notification) error {
	r.items = append(r.items, notification)
	return nil
}

type testEnvironment struct {
	store     *memory.Store
	clock     *platform.FrozenTimeline
	notifier  *notificationRecorder
	campaigns *service.CampaignService
	templates *service.TemplateService
	content   *service.ContentService
	copy      *service.CopyService
	reviews   *service.ReviewService
	versions  *service.VersionService
	dashboard *service.DashboardService
}

func newTestEnvironment() testEnvironment {
	store := memory.NewStore()
	clock := platform.NewFrozenTimeline(time.Date(2026, 8, 22, 8, 0, 0, 0, time.UTC))
	notifier := &notificationRecorder{}
	checksum := platform.SHA256Checksummer{}
	return testEnvironment{
		store: store, clock: clock, notifier: notifier,
		campaigns: service.NewCampaignService(store, clock), templates: service.NewTemplateService(store, clock),
		content: service.NewContentService(store, clock), copy: service.NewCopyService(store, clock),
		reviews:  service.NewReviewService(store, clock, checksum, notifier),
		versions: service.NewVersionService(store, clock, checksum), dashboard: service.NewDashboardService(store, clock, notifier),
	}
}

func operator() domain.Actor {
	return domain.Actor{ID: "operator-1", DisplayName: "运营甲", Role: domain.RoleOperator}
}
func reviewer() domain.Actor {
	return domain.Actor{ID: "reviewer-1", DisplayName: "审核甲", Role: domain.RoleReviewer}
}
func admin() domain.Actor {
	return domain.Actor{ID: "admin-1", DisplayName: "管理员", Role: domain.RoleAdmin}
}

func operation(actor domain.Actor, requestID string) service.Operation {
	return service.Operation{Actor: actor, RequestID: requestID}
}

func createCampaign(t *testing.T, env testEnvironment, code string, channels []domain.ChannelSpec) domain.Campaign {
	t.Helper()
	campaign, err := env.campaigns.Create(context.Background(), operation(operator(), "request-create-"+code), service.CreateCampaignInput{
		Code: code, Name: "活动 " + code, Window: domain.TimeWindow{StartsAt: env.clock.Now().Add(24 * time.Hour), EndsAt: env.clock.Now().Add(72 * time.Hour)},
		Channels: channels, IdempotencyKey: "idem-" + code,
	})
	if err != nil {
		t.Fatalf("create campaign: %v", err)
	}
	return campaign
}

func webChannel() domain.ChannelSpec {
	return domain.ChannelSpec{
		ChannelCode: "web", DisplayName: "官网", RequiredAssets: []string{"hero"}, RequiredCopy: []string{"headline"},
		AllowedFormats: []string{"png", "webp"}, CopyLimits: map[string]int{"headline": 24},
		Dimensions: []domain.DimensionSpec{{Code: "desktop", Label: "桌面", Width: 1200, Height: 480}, {Code: "mobile", Label: "移动", Width: 750, Height: 900}},
	}
}
