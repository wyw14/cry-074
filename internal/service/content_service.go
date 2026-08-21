package service

import (
	"context"
	"fmt"
	"sort"

	"github.com/wyw14/cry-074/internal/application"
	"github.com/wyw14/cry-074/internal/domain"
)

type ContentService struct {
	store application.Store
	clock application.Clock
}

func NewContentService(store application.Store, clock application.Clock) *ContentService {
	return &ContentService{store: store, clock: clock}
}

func (s *ContentService) PatchDraft(ctx context.Context, operation Operation, campaignID, channelCode, dimensionCode string, expectedRevision int64, patch domain.ContentPatch) (domain.ContentDraft, error) {
	if !operation.Actor.CanEdit() {
		return domain.ContentDraft{}, domain.ErrForbidden
	}
	campaign, err := s.store.GetCampaign(ctx, campaignID)
	if err != nil {
		return domain.ContentDraft{}, err
	}
	if !campaign.IsEditable() {
		return domain.ContentDraft{}, fmt.Errorf("%w: campaign content is locked", domain.ErrInvalidTransition)
	}
	channel, exists := campaign.Channel(channelCode)
	if !exists || !containsDimension(channel.Dimensions, dimensionCode) {
		return domain.ContentDraft{}, domain.ErrNotFound
	}
	key := domain.DraftKey(channelCode, dimensionCode)
	draft, exists := campaign.Variants[key]
	if !exists {
		draft = domain.ContentDraft{
			ID: domain.NewID("draft"), CampaignID: campaign.ID, ChannelCode: channelCode, DimensionCode: dimensionCode,
			CopyFields: map[string]string{}, AssetBindings: map[string]string{}, Regions: map[string]domain.RegionValue{}, Overrides: map[string]bool{}, Revision: 1,
		}
	}
	locked, err := s.lockedRegions(ctx, campaign.TemplateID)
	if err != nil {
		return domain.ContentDraft{}, err
	}
	if err := draft.ApplyPatch(patch, locked); err != nil {
		return domain.ContentDraft{}, err
	}
	draft.Revision++
	draft.UpdatedBy = operation.Actor.ID
	draft.UpdatedAt = s.clock.Now()
	campaign.Variants[key] = draft
	campaign.UpdatedBy = operation.Actor.ID
	campaign.UpdatedAt = draft.UpdatedAt
	if err := s.store.UpdateCampaign(ctx, campaign, expectedRevision); err != nil {
		return domain.ContentDraft{}, err
	}
	return draft.Clone(), nil
}

type SyncResult struct {
	SourceKey string   `json:"source_key"`
	Updated   []string `json:"updated"`
	Skipped   []string `json:"skipped"`
}

func (s *ContentService) SyncFrom(ctx context.Context, operation Operation, campaignID, sourceKey string, expectedRevision int64) (SyncResult, error) {
	campaign, err := s.store.GetCampaign(ctx, campaignID)
	if err != nil {
		return SyncResult{}, err
	}
	if !campaign.IsEditable() || !operation.Actor.CanEdit() {
		return SyncResult{}, domain.ErrForbidden
	}
	source, exists := campaign.Variants[sourceKey]
	if !exists {
		return SyncResult{}, domain.ErrNotFound
	}
	result := SyncResult{SourceKey: sourceKey, Updated: []string{}, Skipped: []string{}}
	keys := make([]string, 0, len(campaign.Variants))
	for key := range campaign.Variants {
		if key != sourceKey {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	for _, key := range keys {
		target := campaign.Variants[key].Clone()
		changed := false
		for field, value := range source.CopyFields {
			path := "copy:" + field
			if target.Overrides[path] {
				continue
			}
			if target.CopyFields[field] != value {
				target.CopyFields[field] = value
				changed = true
			}
		}
		for role, assetID := range source.AssetBindings {
			path := "asset:" + role
			if target.Overrides[path] {
				continue
			}
			if target.AssetBindings[role] != assetID {
				target.AssetBindings[role] = assetID
				changed = true
			}
		}
		if !changed {
			result.Skipped = append(result.Skipped, key)
			continue
		}
		target.BasedOnDraftID = source.ID
		target.Revision++
		target.UpdatedBy = operation.Actor.ID
		target.UpdatedAt = s.clock.Now()
		campaign.Variants[key] = target
		result.Updated = append(result.Updated, key)
	}
	campaign.UpdatedBy = operation.Actor.ID
	campaign.UpdatedAt = s.clock.Now()
	if err := s.store.UpdateCampaign(ctx, campaign, expectedRevision); err != nil {
		return SyncResult{}, err
	}
	return result, nil
}

func (s *ContentService) Difference(ctx context.Context, campaignID, leftKey, rightKey string) ([]domain.DraftDifference, error) {
	campaign, err := s.store.GetCampaign(ctx, campaignID)
	if err != nil {
		return nil, err
	}
	left, leftOK := campaign.Variants[leftKey]
	right, rightOK := campaign.Variants[rightKey]
	if !leftOK || !rightOK {
		return nil, domain.ErrNotFound
	}
	return domain.CompareDrafts(left, right), nil
}

func (s *ContentService) lockedRegions(ctx context.Context, templateID string) (map[string]struct{}, error) {
	result := map[string]struct{}{}
	if templateID == "" {
		return result, nil
	}
	template, err := s.store.GetTemplate(ctx, templateID)
	if err != nil {
		return nil, err
	}
	for _, id := range template.LockedRegionIDs() {
		result[id] = struct{}{}
	}
	return result, nil
}

func containsDimension(items []domain.DimensionSpec, code string) bool {
	wanted := domain.NormalizeCode(code)
	for _, item := range items {
		if domain.NormalizeCode(item.Code) == wanted {
			return true
		}
	}
	return false
}
