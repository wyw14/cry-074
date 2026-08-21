package service

import (
	"context"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"github.com/wyw14/cry-074/internal/application"
	"github.com/wyw14/cry-074/internal/domain"
)

type AssetService struct {
	store     application.Store
	files     application.FileStore
	clock     application.Clock
	maxUpload int64
}

func NewAssetService(store application.Store, files application.FileStore, clock application.Clock, maxUpload int64) *AssetService {
	return &AssetService{store: store, files: files, clock: clock, maxUpload: maxUpload}
}

type RegisterAssetInput struct {
	Name           string
	MediaType      string
	AuthorizedFrom time.Time
	AuthorizedTo   time.Time
	UsageScopes    []string
	ReplacementIDs []string
	Reader         io.Reader
}

type storedUpload struct {
	path     string
	size     int64
	checksum string
}

func (s *AssetService) Register(ctx context.Context, operation Operation, input RegisterAssetInput) (domain.Asset, error) {
	if !operation.Actor.CanEdit() {
		return domain.Asset{}, domain.ErrForbidden
	}
	upload, err := s.storeUpload(ctx, input)
	if err != nil {
		return domain.Asset{}, err
	}
	asset := s.assetFromUpload(input, upload)
	if err := asset.Validate(); err != nil {
		s.discardUpload(ctx, upload)
		return domain.Asset{}, err
	}
	if err := s.store.SaveAsset(ctx, asset, 0); err != nil {
		s.discardUpload(ctx, upload)
		return domain.Asset{}, err
	}
	asset.Revision = 1
	return asset, nil
}

func (s *AssetService) storeUpload(ctx context.Context, input RegisterAssetInput) (storedUpload, error) {
	path, size, checksum, err := s.files.Save(ctx, input.Name, input.MediaType, input.Reader, s.maxUpload)
	if err != nil {
		return storedUpload{}, err
	}
	return storedUpload{path: path, size: size, checksum: checksum}, nil
}

func (s *AssetService) discardUpload(ctx context.Context, upload storedUpload) {
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()
	_ = s.files.Delete(cleanup, upload.path)
}

func (s *AssetService) assetFromUpload(input RegisterAssetInput, upload storedUpload) domain.Asset {
	return domain.Asset{
		ID: domain.NewID("asset"), Name: strings.TrimSpace(input.Name), MediaType: strings.ToLower(strings.TrimSpace(input.MediaType)),
		LocalPath: upload.path, SizeBytes: upload.size, Checksum: upload.checksum, Status: domain.AssetActive,
		AuthorizedFrom: input.AuthorizedFrom, AuthorizedTo: input.AuthorizedTo,
		UsageScopes:    append([]string(nil), input.UsageScopes...),
		ReplacementIDs: append([]string(nil), input.ReplacementIDs...), UpdatedAt: s.clock.Now(),
	}
}

func (s *AssetService) Impact(ctx context.Context, assetID, channel string, at time.Time) (domain.AssetImpact, []domain.Asset, error) {
	asset, err := s.store.GetAsset(ctx, assetID)
	if err != nil {
		return domain.AssetImpact{}, nil, err
	}
	usage, err := s.store.FindAssetUsage(ctx, assetID)
	if err != nil {
		return domain.AssetImpact{}, nil, err
	}
	impact := summarizeImpact(asset, usage, channel, at)
	catalog, err := s.store.ListAssets(ctx)
	if err != nil {
		return domain.AssetImpact{}, nil, err
	}
	candidates := domain.RankReplacementCandidates(asset, catalog, at, channel)
	if len(candidates) != 0 {
		impact.ReplacementID = candidates[0].ID
	}
	return impact, candidates, nil
}

func summarizeImpact(asset domain.Asset, usages []domain.AssetImpact, channel string, at time.Time) domain.AssetImpact {
	result := domain.AssetImpact{AssetID: asset.ID, Expired: asset.AvailableAt(at, channel) != nil}
	if len(usages) != 0 {
		result = usages[0]
		result.Expired = asset.AvailableAt(at, channel) != nil
	}
	return result
}

type bindingReplacement struct {
	draftKey string
	role     string
	channel  string
}

type assetReplacementPlan struct {
	changes []bindingReplacement
}

func orderedDraftKeys(campaign domain.Campaign) []string {
	keys := make([]string, 0, len(campaign.Variants))
	for key := range campaign.Variants {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func collectAssetBindings(campaign domain.Campaign, oldAssetID string) []bindingReplacement {
	changes := make([]bindingReplacement, 0)
	for _, key := range orderedDraftKeys(campaign) {
		draft := campaign.Variants[key]
		roles := make([]string, 0, len(draft.AssetBindings))
		for role := range draft.AssetBindings {
			roles = append(roles, role)
		}
		sort.Strings(roles)
		for _, role := range roles {
			if draft.AssetBindings[role] == oldAssetID {
				changes = append(changes, bindingReplacement{draftKey: key, role: role, channel: draft.ChannelCode})
			}
		}
	}
	return changes
}

func authorizeAssetReplacement(campaign domain.Campaign, replacement domain.Asset, changes []bindingReplacement) error {
	if len(changes) == 0 {
		return domain.ErrNotFound
	}
	first := changes[0]
	if err := replacement.AvailableAt(campaign.Window.StartsAt, first.channel); err != nil {
		return fmt.Errorf("replacement unavailable for %s: %w", first.draftKey, err)
	}
	return nil
}

func newAssetReplacementPlan(campaign domain.Campaign, replacement domain.Asset, oldAssetID string) (assetReplacementPlan, error) {
	changes := collectAssetBindings(campaign, oldAssetID)
	if err := authorizeAssetReplacement(campaign, replacement, changes); err != nil {
		return assetReplacementPlan{}, err
	}
	return assetReplacementPlan{changes: changes}, nil
}

func (s *AssetService) ReplaceAcrossCampaign(ctx context.Context, operation Operation, campaignID, oldAssetID, newAssetID string, expectedRevision int64) (domain.Campaign, error) {
	if !operation.Actor.CanEdit() {
		return domain.Campaign{}, domain.ErrForbidden
	}
	var updated domain.Campaign
	err := s.store.WithinTransaction(ctx, func(tx context.Context) error {
		replacement, err := s.store.GetAsset(tx, newAssetID)
		if err != nil {
			return err
		}
		campaign, err := s.store.GetCampaign(tx, campaignID)
		if err != nil {
			return err
		}
		plan, err := newAssetReplacementPlan(campaign, replacement, oldAssetID)
		if err != nil {
			return err
		}
		updated = applyAssetReplacement(campaign, plan.changes, newAssetID)
		updated.UpdatedAt = s.clock.Now()
		updated.UpdatedBy = operation.Actor.ID
		if err := s.store.UpdateCampaign(tx, updated, expectedRevision); err != nil {
			return err
		}
		updated.Revision = expectedRevision + 1
		return nil
	})
	return updated, err
}

func applyAssetReplacement(campaign domain.Campaign, plan []bindingReplacement, replacementID string) domain.Campaign {
	updated := campaign.Clone()
	for _, change := range plan {
		draft := updated.Variants[change.draftKey]
		draft.AssetBindings[change.role] = replacementID
		draft.Overrides["asset:"+change.role] = true
		updated.Variants[change.draftKey] = draft
	}
	return updated
}
