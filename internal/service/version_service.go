package service

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/wyw14/cry-074/internal/application"
	"github.com/wyw14/cry-074/internal/domain"
)

type VersionService struct {
	store    application.Store
	clock    application.Clock
	checksum application.Checksummer
}

func NewVersionService(store application.Store, clock application.Clock, checksum application.Checksummer) *VersionService {
	return &VersionService{store: store, clock: clock, checksum: checksum}
}

func (service *VersionService) Capture(ctx context.Context, operation Operation, campaignID, reason string) (domain.VersionSnapshot, error) {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return domain.VersionSnapshot{}, domain.NewValidationError("SNAPSHOT_REASON_REQUIRED", "版本快照必须填写原因")
	}
	campaign, err := service.store.GetCampaign(ctx, campaignID)
	if err != nil {
		return domain.VersionSnapshot{}, err
	}
	payload, err := json.Marshal(campaign.Clone())
	if err != nil {
		return domain.VersionSnapshot{}, err
	}
	snapshot, err := domain.NewVersionSnapshot(
		campaign,
		reason,
		operation.Actor.ID,
		service.checksum.Bytes(payload),
		service.clock.Now(),
	)
	if err != nil {
		return domain.VersionSnapshot{}, err
	}
	if err := service.store.CreateSnapshot(ctx, snapshot); err != nil {
		return domain.VersionSnapshot{}, err
	}
	return snapshot, nil
}

type comparableSnapshots struct {
	left  domain.VersionSnapshot
	right domain.VersionSnapshot
}

func (service *VersionService) Compare(ctx context.Context, leftID, rightID string) ([]domain.VersionDifference, error) {
	pair, err := service.loadComparison(ctx, leftID, rightID)
	if err != nil {
		return nil, err
	}
	leftCampaign, err := pair.left.DecodeCampaign()
	if err != nil {
		return nil, err
	}
	rightCampaign, err := pair.right.DecodeCampaign()
	if err != nil {
		return nil, err
	}
	return domain.CompareCampaignVersions(leftCampaign, rightCampaign), nil
}

func (service *VersionService) loadComparison(ctx context.Context, leftID, rightID string) (comparableSnapshots, error) {
	left, err := service.store.GetSnapshot(ctx, leftID)
	if err != nil {
		return comparableSnapshots{}, err
	}
	right, err := service.store.GetSnapshot(ctx, rightID)
	if err != nil {
		return comparableSnapshots{}, err
	}
	if left.CampaignID != right.CampaignID {
		return comparableSnapshots{}, domain.NewValidationError("CROSS_CAMPAIGN_COMPARE", "只能比较同一专题的版本")
	}
	return comparableSnapshots{left: left, right: right}, nil
}

func (service *VersionService) List(ctx context.Context, campaignID string) ([]domain.VersionSnapshot, error) {
	return service.store.ListSnapshots(ctx, campaignID)
}

func (service *VersionService) Audit(ctx context.Context, campaignID string, page application.PageRequest) (application.Page[domain.AuditEvent], error) {
	return service.store.ListAudit(ctx, campaignID, page)
}
