package service_test

import (
	"context"
	"testing"

	"github.com/wyw14/cry-074/internal/domain"
)

func TestContentSyncPreservesLocalOverride(t *testing.T) {
	env := newTestEnvironment()
	campaign := createCampaign(t, env, "draft-sync", []domain.ChannelSpec{webChannel()})
	campaign.Variants = map[string]domain.ContentDraft{
		"web:desktop": {ID: "desktop", CampaignID: campaign.ID, ChannelCode: "web", DimensionCode: "desktop", CopyFields: map[string]string{"headline": "新版标题", "subtitle": "统一副标题"}, AssetBindings: map[string]string{"hero": "asset-new"}, Overrides: map[string]bool{}},
		"web:mobile":  {ID: "mobile", CampaignID: campaign.ID, ChannelCode: "web", DimensionCode: "mobile", CopyFields: map[string]string{"headline": "移动专属", "subtitle": "旧副标题"}, AssetBindings: map[string]string{"hero": "asset-old"}, Overrides: map[string]bool{"copy:headline": true}},
	}
	if err := env.store.UpdateCampaign(context.Background(), campaign, campaign.Revision); err != nil {
		t.Fatalf("seed drafts: %v", err)
	}
	campaign.Revision++
	result, err := env.content.SyncFrom(context.Background(), operation(operator(), "sync-drafts"), campaign.ID, "web:desktop", campaign.Revision)
	if err != nil {
		t.Fatalf("sync drafts: %v", err)
	}
	if len(result.Updated) != 1 || result.Updated[0] != "web:mobile" {
		t.Fatalf("unexpected sync result: %#v", result)
	}
	stored, _ := env.store.GetCampaign(context.Background(), campaign.ID)
	mobile := stored.Variants["web:mobile"]
	if mobile.CopyFields["headline"] != "移动专属" || mobile.CopyFields["subtitle"] != "统一副标题" || mobile.AssetBindings["hero"] != "asset-new" {
		t.Fatalf("override or synchronized fields incorrect: %#v", mobile)
	}
}
