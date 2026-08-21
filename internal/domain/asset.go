package domain

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

type AssetStatus string

const (
	AssetActive  AssetStatus = "active"
	AssetExpired AssetStatus = "expired"
	AssetMissing AssetStatus = "missing"
	AssetRevoked AssetStatus = "revoked"
)

type Asset struct {
	ID             string      `json:"id"`
	Name           string      `json:"name"`
	MediaType      string      `json:"media_type"`
	LocalPath      string      `json:"local_path"`
	SizeBytes      int64       `json:"size_bytes"`
	Checksum       string      `json:"checksum"`
	Status         AssetStatus `json:"status"`
	AuthorizedFrom time.Time   `json:"authorized_from"`
	AuthorizedTo   time.Time   `json:"authorized_to"`
	UsageScopes    []string    `json:"usage_scopes"`
	ReplacementIDs []string    `json:"replacement_ids"`
	Revision       int64       `json:"revision"`
	UpdatedAt      time.Time   `json:"updated_at"`
}

func (a Asset) Validate() error {
	if strings.TrimSpace(a.Name) == "" || strings.TrimSpace(a.MediaType) == "" {
		return NewValidationError("INVALID_ASSET", "素材名称和类型不能为空")
	}
	if a.SizeBytes <= 0 || a.Checksum == "" || a.LocalPath == "" {
		return NewValidationError("INVALID_ASSET_FILE", "素材文件信息不完整")
	}
	if a.AuthorizedTo.IsZero() || !a.AuthorizedTo.After(a.AuthorizedFrom) {
		return NewValidationError("INVALID_ASSET_LICENSE", "素材授权时间无效")
	}
	return nil
}

func (a Asset) AvailableAt(at time.Time, channel string) error {
	if a.Status == AssetMissing {
		return fmt.Errorf("%w: asset %s", ErrMissingResource, a.ID)
	}
	if a.Status == AssetRevoked || a.Status == AssetExpired || at.Before(a.AuthorizedFrom) || !at.Before(a.AuthorizedTo) {
		return fmt.Errorf("%w: asset %s", ErrExpiredAsset, a.ID)
	}
	wanted := NormalizeCode(channel)
	for _, scope := range a.UsageScopes {
		if NormalizeCode(scope) == wanted || NormalizeCode(scope) == "all" {
			return nil
		}
	}
	return fmt.Errorf("%w: asset %s not licensed for %s", ErrForbidden, a.ID, channel)
}

type AssetImpact struct {
	AssetID       string   `json:"asset_id"`
	CampaignIDs   []string `json:"campaign_ids"`
	DraftKeys     []string `json:"draft_keys"`
	Expired       bool     `json:"expired"`
	ReplacementID string   `json:"replacement_id,omitempty"`
}

func RankReplacementCandidates(original Asset, candidates []Asset, at time.Time, channel string) []Asset {
	eligible := make([]Asset, 0)
	for _, candidate := range candidates {
		if candidate.ID == original.ID || candidate.MediaType != original.MediaType {
			continue
		}
		if err := candidate.AvailableAt(at, channel); err == nil {
			eligible = append(eligible, candidate)
		}
	}
	sort.SliceStable(eligible, func(i, j int) bool {
		leftPreferred := containsString(original.ReplacementIDs, eligible[i].ID)
		rightPreferred := containsString(original.ReplacementIDs, eligible[j].ID)
		if leftPreferred != rightPreferred {
			return leftPreferred
		}
		return eligible[i].AuthorizedTo.After(eligible[j].AuthorizedTo)
	})
	return eligible
}

func containsString(items []string, wanted string) bool {
	for _, item := range items {
		if item == wanted {
			return true
		}
	}
	return false
}
