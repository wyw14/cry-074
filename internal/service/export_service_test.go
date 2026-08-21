package service_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/wyw14/cry-074/internal/domain"
	"github.com/wyw14/cry-074/internal/platform"
	"github.com/wyw14/cry-074/internal/service"
)

func TestExportValidationBlocksUnavailableChannelResources(t *testing.T) {
	env := newTestEnvironment()
	campaign := createCampaign(t, env, "export-validation", []domain.ChannelSpec{webChannel()})
	campaign.Variants = map[string]domain.ContentDraft{
		"web:desktop": {ID: "desktop", CampaignID: campaign.ID, ChannelCode: "web", DimensionCode: "desktop", CopyFields: map[string]string{"headline": "完整标题"}, AssetBindings: map[string]string{}, Overrides: map[string]bool{}},
	}
	if err := env.store.UpdateCampaign(context.Background(), campaign, campaign.Revision); err != nil {
		t.Fatal(err)
	}
	campaign.Revision++
	exports := service.NewExportService(env.store, env.clock, platform.LocalPackageWriter{Root: t.TempDir()})
	task, err := exports.Create(context.Background(), operation(operator(), "create-export"), service.CreateExportInput{
		CampaignID: campaign.ID, CampaignRev: campaign.Revision, Channels: []string{"web"}, Format: "png",
		Preset: domain.CompressionPreset{Name: "web", Quality: 90, MaxBytes: 1024 * 1024, ArchiveMode: "zip"}, IdempotencyKey: "export-key",
	})
	if err != nil {
		t.Fatalf("create export: %v", err)
	}
	validation, err := exports.Validate(context.Background(), task)
	if err != nil {
		t.Fatal(err)
	}
	if validation.Valid() || len(validation.Issues) < 2 {
		t.Fatalf("expected missing mobile draft and hero resource: %#v", validation.Issues)
	}
}

func TestExportProcessWritesChecksummedLocalPackage(t *testing.T) {
	env := newTestEnvironment()
	campaign := createCampaign(t, env, "export-package", []domain.ChannelSpec{{
		ChannelCode: "web", DisplayName: "官网", RequiredCopy: []string{"headline"}, AllowedFormats: []string{"png"},
		Dimensions: []domain.DimensionSpec{{Code: "desktop", Width: 1200, Height: 480}},
	}})
	campaign.Variants = map[string]domain.ContentDraft{
		"web:desktop": {ID: "desktop", CampaignID: campaign.ID, ChannelCode: "web", DimensionCode: "desktop", CopyFields: map[string]string{"headline": "完整标题"}, AssetBindings: map[string]string{}, Overrides: map[string]bool{}},
	}
	if err := env.store.UpdateCampaign(context.Background(), campaign, campaign.Revision); err != nil {
		t.Fatal(err)
	}
	campaign.Revision++
	delivery := t.TempDir()
	exports := service.NewExportService(env.store, env.clock, platform.LocalPackageWriter{Root: delivery})
	task, err := exports.Create(context.Background(), operation(operator(), "create-package"), service.CreateExportInput{
		CampaignID: campaign.ID, CampaignRev: campaign.Revision, Channels: []string{"web"}, Format: "png",
		Preset: domain.CompressionPreset{Name: "web", Quality: 90, MaxBytes: 1024 * 1024, ArchiveMode: "zip"}, IdempotencyKey: "package-key",
	})
	if err != nil {
		t.Fatal(err)
	}
	completed, err := exports.Process(context.Background(), task.ID)
	if err != nil {
		t.Fatalf("process export: %v", err)
	}
	if completed.State != domain.ExportCompleted || len(completed.PackageSHA256) != 64 {
		t.Fatalf("unexpected export: %#v", completed)
	}
	if _, err := os.Stat(filepath.Clean(completed.PackagePath)); err != nil {
		t.Fatalf("package missing: %v", err)
	}
}
