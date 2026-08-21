package service_test

import (
	"context"
	"testing"

	"github.com/wyw14/cry-074/internal/domain"
)

func TestBatchReplaceRollsBackEveryDraftWhenPolicyFails(t *testing.T) {
	env := newTestEnvironment()
	campaign := createCampaign(t, env, "copy-rollback", []domain.ChannelSpec{webChannel()})
	campaign.Variants = map[string]domain.ContentDraft{
		"web:desktop": {ID: "desktop", CampaignID: campaign.ID, ChannelCode: "web", DimensionCode: "desktop", CopyFields: map[string]string{"headline": "春季发布"}, AssetBindings: map[string]string{}, Overrides: map[string]bool{}},
		"web:mobile":  {ID: "mobile", CampaignID: campaign.ID, ChannelCode: "web", DimensionCode: "mobile", CopyFields: map[string]string{"headline": "春季预告"}, AssetBindings: map[string]string{}, Overrides: map[string]bool{}},
	}
	if err := env.store.UpdateCampaign(context.Background(), campaign, campaign.Revision); err != nil {
		t.Fatal(err)
	}
	campaign.Revision++
	_, err := env.copy.BatchReplace(context.Background(), operation(operator(), "replace-copy"), campaign.ID, campaign.Revision,
		[]domain.ReplacementRule{{Find: "春季", Replace: "禁用词", Fields: []string{"headline"}}},
		map[string]domain.CopyPolicy{"web": {ChannelCode: "web", FieldLimits: map[string]int{"headline": 20}, Terms: []domain.SensitiveTerm{{Term: "禁用词", Severity: "block"}}}},
	)
	if err == nil {
		t.Fatal("expected copy policy rejection")
	}
	stored, getErr := env.store.GetCampaign(context.Background(), campaign.ID)
	if getErr != nil {
		t.Fatal(getErr)
	}
	if stored.Variants["web:desktop"].CopyFields["headline"] != "春季发布" || stored.Variants["web:mobile"].CopyFields["headline"] != "春季预告" {
		t.Fatalf("transaction did not roll back: %#v", stored.Variants)
	}
}
