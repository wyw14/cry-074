package service_test

import (
	"context"
	"testing"

	"github.com/wyw14/cry-074/internal/domain"
)

func TestBatchReplaceAppliesToAllCopyFieldsWhenNoneSelected(t *testing.T) {
	env := newTestEnvironment()
	campaign := createCampaign(t, env, "copy-all-fields", []domain.ChannelSpec{webChannel()})
	campaign.Variants = map[string]domain.ContentDraft{
		"web:desktop": {ID: "desktop", CampaignID: campaign.ID, ChannelCode: "web", DimensionCode: "desktop", CopyFields: map[string]string{"headline": "春季发布", "subtitle": "春季优惠"}, AssetBindings: map[string]string{}, Overrides: map[string]bool{}},
		"web:mobile":  {ID: "mobile", CampaignID: campaign.ID, ChannelCode: "web", DimensionCode: "mobile", CopyFields: map[string]string{"headline": "春季预告", "subtitle": "春季来啦"}, AssetBindings: map[string]string{}, Overrides: map[string]bool{}},
	}
	if err := env.store.UpdateCampaign(context.Background(), campaign, campaign.Revision); err != nil {
		t.Fatalf("seed drafts: %v", err)
	}
	campaign.Revision++
	// No Fields selected — the UI contract is to replace across every copy field.
	result, err := env.copy.BatchReplace(context.Background(), operation(operator(), "replace-copy"), campaign.ID, campaign.Revision,
		[]domain.ReplacementRule{{Find: "春季", Replace: "盛夏"}},
		map[string]domain.CopyPolicy{"web": {ChannelCode: "web", FieldLimits: map[string]int{"headline": 24, "subtitle": 24}}},
	)
	if err != nil {
		t.Fatalf("batch replace failed: %v", err)
	}
	if len(result.AffectedKeys) != 2 {
		t.Fatalf("expected both drafts affected, got %#v", result.AffectedKeys)
	}
	for _, key := range []string{"web:desktop:headline", "web:desktop:subtitle", "web:mobile:headline", "web:mobile:subtitle"} {
		if result.Changed[key] == 0 {
			t.Fatalf("expected change recorded for %s, got %#v", key, result.Changed)
		}
	}
	stored, _ := env.store.GetCampaign(context.Background(), campaign.ID)
	if stored.Variants["web:desktop"].CopyFields["headline"] != "盛夏发布" || stored.Variants["web:desktop"].CopyFields["subtitle"] != "盛夏优惠" {
		t.Fatalf("desktop fields not replaced: %#v", stored.Variants["web:desktop"].CopyFields)
	}
	if stored.Variants["web:mobile"].CopyFields["headline"] != "盛夏预告" || stored.Variants["web:mobile"].CopyFields["subtitle"] != "盛夏来啦" {
		t.Fatalf("mobile fields not replaced: %#v", stored.Variants["web:mobile"].CopyFields)
	}
	if !stored.Variants["web:desktop"].Overrides["copy:headline"] || !stored.Variants["web:desktop"].Overrides["copy:subtitle"] {
		t.Fatalf("overrides not marked: %#v", stored.Variants["web:desktop"].Overrides)
	}
}

func TestBatchReplaceRollsBackEveryDraftWhenPolicyFails(t *testing.T) {
	env := newTestEnvironment()
	campaign := createCampaign(t, env, "copy-rollback", []domain.ChannelSpec{webChannel()})
	campaign.Variants = map[string]domain.ContentDraft{
		"web:desktop": {ID: "desktop", CampaignID: campaign.ID, ChannelCode: "web", DimensionCode: "desktop", CopyFields: map[string]string{"headline": "春季发布", "subtitle": "春季优惠"}, AssetBindings: map[string]string{}, Overrides: map[string]bool{}},
		"web:mobile":  {ID: "mobile", CampaignID: campaign.ID, ChannelCode: "web", DimensionCode: "mobile", CopyFields: map[string]string{"headline": "春季预告", "subtitle": "春季来啦"}, AssetBindings: map[string]string{}, Overrides: map[string]bool{}},
	}
	if err := env.store.UpdateCampaign(context.Background(), campaign, campaign.Revision); err != nil {
		t.Fatal(err)
	}
	campaign.Revision++
	// No Fields selected: replacement targets every copy field, and a resulting
	// violation must roll back the entire batch including the other draft.
	_, err := env.copy.BatchReplace(context.Background(), operation(operator(), "replace-copy"), campaign.ID, campaign.Revision,
		[]domain.ReplacementRule{{Find: "春季", Replace: "禁用词"}},
		map[string]domain.CopyPolicy{"web": {ChannelCode: "web", FieldLimits: map[string]int{"headline": 20}, Terms: []domain.SensitiveTerm{{Term: "禁用词", Severity: "block"}}}},
	)
	if err == nil {
		t.Fatal("expected copy policy rejection")
	}
	stored, getErr := env.store.GetCampaign(context.Background(), campaign.ID)
	if getErr != nil {
		t.Fatal(getErr)
	}
	if stored.Variants["web:desktop"].CopyFields["headline"] != "春季发布" || stored.Variants["web:desktop"].CopyFields["subtitle"] != "春季优惠" {
		t.Fatalf("desktop transaction did not roll back: %#v", stored.Variants["web:desktop"].CopyFields)
	}
	if stored.Variants["web:mobile"].CopyFields["headline"] != "春季预告" || stored.Variants["web:mobile"].CopyFields["subtitle"] != "春季来啦" {
		t.Fatalf("mobile transaction did not roll back: %#v", stored.Variants["web:mobile"].CopyFields)
	}
}
