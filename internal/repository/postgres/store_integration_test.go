package postgres_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/wyw14/cry-074/internal/domain"
	"github.com/wyw14/cry-074/internal/repository/postgres"
)

func TestCampaignTransactionRollsBackInPostgres(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL not configured")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	store, err := postgres.Open(ctx, databaseURL)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	now := time.Now().UTC()
	campaign := domain.Campaign{
		ID: domain.NewID("integration"), Code: domain.NewID("code"), Name: "事务回滚测试", State: domain.CampaignDraft,
		Window:   domain.TimeWindow{StartsAt: now.Add(time.Hour), EndsAt: now.Add(2 * time.Hour)},
		Channels: []domain.ChannelSpec{{ChannelCode: "web", DisplayName: "官网", AllowedFormats: []string{"png"}, Dimensions: []domain.DimensionSpec{{Code: "hero", Width: 1200, Height: 480}}}},
		Variants: map[string]domain.ContentDraft{}, Revision: 1, CreatedBy: "integration", UpdatedBy: "integration", CreatedAt: now, UpdatedAt: now,
	}
	sentinel := errors.New("force rollback")
	err = store.WithinTransaction(ctx, func(tx context.Context) error {
		if err := store.CreateCampaign(tx, campaign, domain.NewID("idem")); err != nil {
			return err
		}
		return sentinel
	})
	if !errors.Is(err, sentinel) {
		t.Fatalf("expected sentinel rollback error, got %v", err)
	}
	if _, err := store.GetCampaign(ctx, campaign.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("campaign survived rollback: %v", err)
	}
}
