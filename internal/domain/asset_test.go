package domain_test

import (
	"testing"
	"time"

	"github.com/wyw14/cry-074/internal/domain"
)

func TestAssetAvailabilityChecksWindowAndScope(t *testing.T) {
	now := time.Date(2026, 8, 22, 8, 0, 0, 0, time.UTC)
	asset := domain.Asset{ID: "asset", Status: domain.AssetActive, AuthorizedFrom: now.Add(-time.Hour), AuthorizedTo: now.Add(time.Hour), UsageScopes: []string{"web"}}
	if err := asset.AvailableAt(now, "web"); err != nil {
		t.Fatalf("asset should be available: %v", err)
	}
	if err := asset.AvailableAt(now, "app"); err == nil {
		t.Fatal("asset should reject unlicensed channel")
	}
	if err := asset.AvailableAt(now.Add(2*time.Hour), "web"); err == nil {
		t.Fatal("asset should expire at authorization end")
	}
}

func TestReplacementRankingPrefersConfiguredCandidate(t *testing.T) {
	now := time.Now().UTC()
	original := domain.Asset{ID: "old", MediaType: "image/png", ReplacementIDs: []string{"preferred"}}
	candidates := []domain.Asset{
		{ID: "longer", MediaType: "image/png", Status: domain.AssetActive, AuthorizedFrom: now.Add(-time.Hour), AuthorizedTo: now.Add(72 * time.Hour), UsageScopes: []string{"web"}},
		{ID: "preferred", MediaType: "image/png", Status: domain.AssetActive, AuthorizedFrom: now.Add(-time.Hour), AuthorizedTo: now.Add(24 * time.Hour), UsageScopes: []string{"web"}},
	}
	ranked := domain.RankReplacementCandidates(original, candidates, now, "web")
	if len(ranked) != 2 || ranked[0].ID != "preferred" {
		t.Fatalf("unexpected ranking: %#v", ranked)
	}
}
