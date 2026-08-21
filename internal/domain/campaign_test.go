package domain_test

import (
	"testing"
	"time"

	"github.com/wyw14/cry-074/internal/domain"
)

func TestCampaignValidateForCreateRejectsDuplicateChannels(t *testing.T) {
	now := time.Date(2026, 8, 22, 8, 0, 0, 0, time.UTC)
	channel := domain.ChannelSpec{ChannelCode: "web", DisplayName: "站点", AllowedFormats: []string{"png"}, Dimensions: []domain.DimensionSpec{{Code: "hero", Width: 1200, Height: 480}}}
	campaign := domain.Campaign{Code: "launch", Name: "秋季活动", Window: domain.TimeWindow{StartsAt: now.Add(time.Hour), EndsAt: now.Add(2 * time.Hour)}, Channels: []domain.ChannelSpec{channel, channel}}
	if err := campaign.ValidateForCreate(); err == nil {
		t.Fatal("expected duplicate channel validation error")
	}
}

func TestTimeWindowOverlapUsesHalfOpenIntervals(t *testing.T) {
	now := time.Date(2026, 8, 22, 8, 0, 0, 0, time.UTC)
	left := domain.TimeWindow{StartsAt: now, EndsAt: now.Add(time.Hour)}
	right := domain.TimeWindow{StartsAt: now.Add(time.Hour), EndsAt: now.Add(2 * time.Hour)}
	if left.Overlaps(right) {
		t.Fatal("adjacent windows must not overlap")
	}
	if !left.Overlaps(domain.TimeWindow{StartsAt: now.Add(30 * time.Minute), EndsAt: now.Add(90 * time.Minute)}) {
		t.Fatal("intersecting windows must overlap")
	}
}
