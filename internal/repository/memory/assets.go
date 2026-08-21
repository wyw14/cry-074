package memory

import (
	"context"
	"sort"

	"github.com/wyw14/cry-074/internal/domain"
)

func (s *Store) SaveAsset(ctx context.Context, asset domain.Asset, expectedRevision int64) error {
	unlock := s.writeLock(ctx)
	defer unlock()
	if err := asset.Validate(); err != nil {
		return err
	}
	current, exists := s.data(ctx).assets[asset.ID]
	if exists && current.Revision != expectedRevision {
		return &domain.ConflictError{Resource: "asset", Expected: expectedRevision, Actual: current.Revision}
	}
	if !exists && expectedRevision != 0 {
		return domain.ErrNotFound
	}
	asset.Revision = expectedRevision + 1
	s.data(ctx).assets[asset.ID] = asset
	return nil
}

func (s *Store) GetAsset(ctx context.Context, id string) (domain.Asset, error) {
	unlock := s.readLock(ctx)
	defer unlock()
	asset, exists := s.data(ctx).assets[id]
	if !exists {
		return domain.Asset{}, domain.ErrNotFound
	}
	return asset, nil
}

func (s *Store) ListAssets(ctx context.Context) ([]domain.Asset, error) {
	unlock := s.readLock(ctx)
	defer unlock()
	items := make([]domain.Asset, 0, len(s.data(ctx).assets))
	for _, asset := range s.data(ctx).assets {
		items = append(items, asset)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })
	return items, nil
}

func (s *Store) FindAssetUsage(ctx context.Context, assetID string) ([]domain.AssetImpact, error) {
	unlock := s.readLock(ctx)
	defer unlock()
	if _, exists := s.data(ctx).assets[assetID]; !exists {
		return nil, domain.ErrNotFound
	}
	impact := domain.AssetImpact{AssetID: assetID}
	seenCampaigns := map[string]struct{}{}
	for _, campaign := range s.data(ctx).campaigns {
		for key, draft := range campaign.Variants {
			used := false
			for _, boundID := range draft.AssetBindings {
				if boundID == assetID {
					used = true
					break
				}
			}
			if used {
				impact.DraftKeys = append(impact.DraftKeys, key)
				seenCampaigns[campaign.ID] = struct{}{}
			}
		}
	}
	for id := range seenCampaigns {
		impact.CampaignIDs = append(impact.CampaignIDs, id)
	}
	sort.Strings(impact.CampaignIDs)
	sort.Strings(impact.DraftKeys)
	if len(impact.CampaignIDs) == 0 {
		return []domain.AssetImpact{}, nil
	}
	return []domain.AssetImpact{impact}, nil
}
