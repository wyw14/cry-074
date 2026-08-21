package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/wyw14/cry-074/internal/application"
	"github.com/wyw14/cry-074/internal/domain"
)

type TemplateService struct {
	store application.Store
	clock application.Clock
}

func NewTemplateService(store application.Store, clock application.Clock) *TemplateService {
	return &TemplateService{store: store, clock: clock}
}

func (s *TemplateService) Save(ctx context.Context, operation Operation, template domain.CampaignTemplate) (domain.CampaignTemplate, error) {
	if err := operation.Validate(); err != nil {
		return domain.CampaignTemplate{}, err
	}
	if !operation.Actor.CanAdminister() && operation.Actor.Role != domain.RoleDesigner {
		return domain.CampaignTemplate{}, domain.ErrForbidden
	}
	if template.ID == "" {
		template.ID = domain.NewID("template")
	}
	if template.Version == 0 {
		template.Version = 1
	}
	if template.CreatedAt.IsZero() {
		template.CreatedAt = s.clock.Now()
	}
	if err := template.Validate(); err != nil {
		return domain.CampaignTemplate{}, err
	}
	if err := s.store.SaveTemplate(ctx, template); err != nil {
		return domain.CampaignTemplate{}, err
	}
	return template, nil
}

func (s *TemplateService) Apply(ctx context.Context, operation Operation, campaignID, templateID string, variables map[string]string, expectedRevision int64) (domain.Campaign, error) {
	if err := operation.Validate(); err != nil {
		return domain.Campaign{}, err
	}
	if !operation.Actor.CanEdit() {
		return domain.Campaign{}, domain.ErrForbidden
	}
	campaign, err := s.store.GetCampaign(ctx, campaignID)
	if err != nil {
		return domain.Campaign{}, err
	}
	if !campaign.IsEditable() {
		return domain.Campaign{}, fmt.Errorf("%w: campaign is not editable", domain.ErrInvalidTransition)
	}
	template, err := s.store.GetTemplate(ctx, templateID)
	if err != nil {
		return domain.Campaign{}, err
	}
	if template.Archived {
		return domain.Campaign{}, domain.NewValidationError("TEMPLATE_ARCHIVED", "已归档模板不能继续应用")
	}
	values, err := template.Render(normalizeVariables(variables))
	if err != nil {
		return domain.Campaign{}, err
	}
	before := campaign.Clone()
	application := templateApplication{
		templateID: template.ID,
		values:     values,
		actorID:    operation.Actor.ID,
		appliedAt:  s.clock.Now(),
	}
	campaign = applyTemplateApplication(campaign, application)
	campaign.UpdatedBy = operation.Actor.ID
	campaign.UpdatedAt = application.appliedAt
	err = s.store.WithinTransaction(ctx, func(tx context.Context) error {
		if err := s.store.UpdateCampaign(tx, campaign, expectedRevision); err != nil {
			return err
		}
		campaign.Revision = expectedRevision + 1
		event, err := domain.NewAuditEvent(
			operation.Actor,
			"template.applied",
			"campaign",
			campaign.ID,
			operation.RequestID,
			before,
			campaign,
			campaign.UpdatedAt,
		)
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

type templateApplication struct {
	templateID string
	values     map[string]string
	actorID    string
	appliedAt  time.Time
}

func applyTemplateApplication(campaign domain.Campaign, application templateApplication) domain.Campaign {
	updated := campaign.Clone()
	updated.TemplateID = application.templateID
	if updated.Variants == nil {
		updated.Variants = map[string]domain.ContentDraft{}
	}
	for _, channel := range updated.Channels {
		for _, dimension := range channel.Dimensions {
			key := domain.DraftKey(channel.ChannelCode, dimension.Code)
			draft, exists := updated.Variants[key]
			if !exists {
				draft = domain.ContentDraft{
					ID:            domain.NewID("draft"),
					CampaignID:    updated.ID,
					ChannelCode:   channel.ChannelCode,
					DimensionCode: dimension.Code,
					CopyFields:    map[string]string{},
					AssetBindings: map[string]string{},
					Regions:       map[string]domain.RegionValue{},
					Overrides:     map[string]bool{},
					Revision:      1,
				}
			}
			for name, value := range application.values {
				draft.CopyFields[name] = value
			}
			draft.UpdatedBy = application.actorID
			draft.UpdatedAt = application.appliedAt
			updated.Variants[key] = draft
		}
	}
	return updated
}

func (s *TemplateService) List(ctx context.Context) ([]domain.CampaignTemplate, error) {
	return s.store.ListTemplates(ctx)
}

func normalizeVariables(values map[string]string) map[string]string {
	normalized := make(map[string]string, len(values))
	for key, value := range values {
		normalized[domain.NormalizeCode(key)] = strings.TrimSpace(value)
	}
	return normalized
}
