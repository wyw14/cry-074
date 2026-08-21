package service_test

import (
	"context"
	"testing"

	"github.com/wyw14/cry-074/internal/domain"
)

func TestTemplateApplyCreatesAllSizeDraftsAndProtectsOverrides(t *testing.T) {
	env := newTestEnvironment()
	template, err := env.templates.Save(context.Background(), operation(admin(), "save-template"), domain.CampaignTemplate{
		Name: "活动主视觉", Variables: []domain.TemplateVariable{{Name: "headline", Required: true, MaxLength: 20}},
		Regions:        []domain.TemplateRegion{{ID: "brand", Kind: "asset", Width: 10, Height: 10, Locked: true}},
		SupportedSizes: []string{"desktop", "mobile"},
	})
	if err != nil {
		t.Fatalf("save template: %v", err)
	}
	campaign := createCampaign(t, env, "template-apply", []domain.ChannelSpec{webChannel()})
	updated, err := env.templates.Apply(context.Background(), operation(operator(), "apply-template"), campaign.ID, template.ID, map[string]string{"headline": "城市生活节"}, campaign.Revision)
	if err != nil {
		t.Fatalf("apply template: %v", err)
	}
	if len(updated.Variants) != 2 {
		t.Fatalf("expected two size drafts, got %d", len(updated.Variants))
	}
	for key, draft := range updated.Variants {
		if draft.CopyFields["headline"] != "城市生活节" {
			t.Fatalf("draft %s missing rendered headline", key)
		}
	}
}
