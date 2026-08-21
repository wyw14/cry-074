package domain_test

import (
	"testing"

	"github.com/wyw14/cry-074/internal/domain"
)

func TestContentPatchProtectsLockedRegion(t *testing.T) {
	draft := domain.ContentDraft{CopyFields: map[string]string{}, AssetBindings: map[string]string{}, Regions: map[string]domain.RegionValue{}, Overrides: map[string]bool{}}
	err := draft.ApplyPatch(domain.ContentPatch{Regions: map[string]domain.RegionValue{"brand": {Text: "changed"}}}, map[string]struct{}{"brand": {}})
	if err == nil {
		t.Fatal("expected locked region error")
	}
}

func TestCompareDraftsReportsCopyAndAssetDifferences(t *testing.T) {
	base := domain.ContentDraft{CopyFields: map[string]string{"headline": "A"}, AssetBindings: map[string]string{"hero": "asset-a"}}
	other := domain.ContentDraft{CopyFields: map[string]string{"headline": "B"}, AssetBindings: map[string]string{"hero": "asset-b"}, Overrides: map[string]bool{"copy:headline": true}}
	differences := domain.CompareDrafts(base, other)
	if len(differences) != 2 {
		t.Fatalf("expected two differences, got %#v", differences)
	}
	if differences[1].Path != "copy:headline" || !differences[1].Overridden {
		t.Fatalf("unexpected copy difference: %#v", differences[1])
	}
}
