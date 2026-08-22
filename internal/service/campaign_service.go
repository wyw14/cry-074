package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/wyw14/cry-074/internal/application"
	"github.com/wyw14/cry-074/internal/domain"
)

type CampaignService struct {
	store application.Store
	clock application.Clock
}

func NewCampaignService(store application.Store, clock application.Clock) *CampaignService {
	return &CampaignService{store: store, clock: clock}
}

type CreateCampaignInput struct {
	Code           string
	Name           string
	Description    string
	Window         domain.TimeWindow
	Channels       []domain.ChannelSpec
	TemplateID     string
	IdempotencyKey string
}

func (s *CampaignService) Create(ctx context.Context, operation Operation, input CreateCampaignInput) (domain.Campaign, error) {
	if err := operation.Validate(); err != nil {
		return domain.Campaign{}, err
	}
	if !operation.Actor.CanEdit() {
		return domain.Campaign{}, domain.ErrForbidden
	}
	if strings.TrimSpace(input.IdempotencyKey) == "" {
		return domain.Campaign{}, domain.NewValidationError("MISSING_IDEMPOTENCY_KEY", "创建专题需要幂等键")
	}
	now := s.clock.Now()
	campaign := domain.Campaign{
		ID:          domain.NewID("campaign"),
		Code:        domain.NormalizeCode(input.Code),
		Name:        strings.TrimSpace(input.Name),
		Description: strings.TrimSpace(input.Description),
		State:       domain.CampaignDraft,
		Window:      input.Window,
		Channels:    append([]domain.ChannelSpec(nil), input.Channels...),
		Variants:    map[string]domain.ContentDraft{},
		TemplateID:  input.TemplateID,
		Revision:    1,
		CreatedBy:   operation.Actor.ID,
		UpdatedBy:   operation.Actor.ID,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := campaign.ValidateForCreate(); err != nil {
		return domain.Campaign{}, err
	}
	err := s.store.WithinTransaction(ctx, func(tx context.Context) error {
		if err := s.store.CreateCampaign(tx, campaign, input.IdempotencyKey); err != nil {
			if errors.Is(err, domain.ErrIdempotency) {
				existing, findErr := s.store.GetCampaignByCode(tx, campaign.Code)
				if findErr == nil {
					campaign = existing
					return nil
				}
			}
			return err
		}
		event, err := domain.NewAuditEvent(operation.Actor, "campaign.created", "campaign", campaign.ID, operation.RequestID, nil, campaign, now)
		if err != nil {
			return err
		}
		return s.store.AppendAudit(tx, event)
	})
	if err != nil {
		return domain.Campaign{}, err
	}
	return campaign.Clone(), nil
}

func (s *CampaignService) UpdateWindow(ctx context.Context, operation Operation, campaignID string, expectedRevision int64, window domain.TimeWindow) (domain.Campaign, error) {
	if err := operation.Validate(); err != nil {
		return domain.Campaign{}, err
	}
	if !operation.Actor.CanEdit() {
		return domain.Campaign{}, domain.ErrForbidden
	}
	if err := window.Validate(); err != nil {
		return domain.Campaign{}, err
	}
	campaign, err := s.store.GetCampaign(ctx, campaignID)
	if err != nil {
		return domain.Campaign{}, err
	}
	if !campaign.IsEditable() {
		return domain.Campaign{}, fmt.Errorf("%w: finalized campaign must derive a version", domain.ErrInvalidTransition)
	}
	before := campaign.Clone()
	campaign.Window = window
	campaign.UpdatedBy = operation.Actor.ID
	campaign.UpdatedAt = s.clock.Now()
	if err := s.store.WithinTransaction(ctx, func(tx context.Context) error {
		if err := s.store.UpdateCampaign(tx, campaign, expectedRevision); err != nil {
			return err
		}
		campaign.Revision = expectedRevision + 1
		event, err := domain.NewAuditEvent(operation.Actor, "campaign.window_updated", "campaign", campaign.ID, operation.RequestID, before, campaign, campaign.UpdatedAt)
		if err != nil {
			return err
		}
		return s.store.AppendAudit(tx, event)
	}); err != nil {
		return domain.Campaign{}, err
	}
	return campaign, nil
}

func (s *CampaignService) DeriveVersion(ctx context.Context, operation Operation, campaignID, newCode, newName, idempotencyKey string) (domain.Campaign, error) {
	if err := operation.Validate(); err != nil {
		return domain.Campaign{}, err
	}
	if !operation.Actor.CanEdit() {
		return domain.Campaign{}, domain.ErrForbidden
	}
	if strings.TrimSpace(idempotencyKey) == "" {
		return domain.Campaign{}, domain.NewValidationError("MISSING_IDEMPOTENCY_KEY", "派生专题需要幂等键")
	}
	parent, err := s.store.GetCampaign(ctx, campaignID)
	if err != nil {
		return domain.Campaign{}, err
	}
	if parent.State != domain.CampaignFinalized && parent.State != domain.CampaignArchived {
		return domain.Campaign{}, fmt.Errorf("%w: only finalized or archived campaigns can derive", domain.ErrInvalidTransition)
	}
	now := s.clock.Now()
	derived := domain.Campaign{
		ID:              domain.NewID("campaign"),
		Code:            domain.NormalizeCode(newCode),
		Name:            strings.TrimSpace(newName),
		Description:     parent.Description,
		State:           domain.CampaignDraft,
		Window:          parent.Window,
		Channels:        append([]domain.ChannelSpec(nil), parent.Channels...),
		Variants:        map[string]domain.ContentDraft{},
		TemplateID:      parent.TemplateID,
		ParentVersionID: parent.ID,
		Revision:        1,
		CreatedBy:       operation.Actor.ID,
		UpdatedBy:       operation.Actor.ID,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	for key, parentDraft := range parent.Variants {
		draft := parentDraft.Clone()
		draft.ID = domain.NewID("draft")
		draft.CampaignID = derived.ID
		draft.BasedOnDraftID = parentDraft.ID
		draft.Revision = 1
		draft.UpdatedBy = operation.Actor.ID
		draft.UpdatedAt = now
		derived.Variants[key] = draft
	}
	if err := derived.ValidateForCreate(); err != nil {
		return domain.Campaign{}, err
	}
	err = s.store.WithinTransaction(ctx, func(tx context.Context) error {
		if err := s.store.CreateCampaign(tx, derived, idempotencyKey); err != nil {
			return err
		}
		event, err := domain.NewAuditEvent(
			operation.Actor,
			"campaign.version_derived",
			"campaign",
			derived.ID,
			operation.RequestID,
			parent,
			derived,
			now,
		)
		if err != nil {
			return err
		}
		return s.store.AppendAudit(tx, event)
	})
	if err != nil {
		return domain.Campaign{}, err
	}
	return derived.Clone(), nil
}

func (s *CampaignService) List(ctx context.Context, page application.PageRequest) (application.Page[domain.Campaign], error) {
	return s.store.ListCampaigns(ctx, page)
}

func (s *CampaignService) Get(ctx context.Context, id string) (domain.Campaign, error) {
	return s.store.GetCampaign(ctx, id)
}
