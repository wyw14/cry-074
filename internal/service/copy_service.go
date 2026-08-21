package service

import (
	"context"
	"fmt"
	"sort"

	"github.com/wyw14/cry-074/internal/application"
	"github.com/wyw14/cry-074/internal/domain"
)

type CopyService struct {
	store application.Store
	clock application.Clock
}

func NewCopyService(store application.Store, clock application.Clock) *CopyService {
	return &CopyService{store: store, clock: clock}
}

type BatchReplaceResult struct {
	CampaignID   string                 `json:"campaign_id"`
	Changed      map[string]int         `json:"changed"`
	Violations   []domain.CopyViolation `json:"violations"`
	RolledBack   bool                   `json:"rolled_back"`
	NewRevision  int64                  `json:"new_revision"`
	AffectedKeys []string               `json:"affected_keys"`
}

func (s *CopyService) BatchReplace(ctx context.Context, operation Operation, campaignID string, expectedRevision int64, rules []domain.ReplacementRule, policies map[string]domain.CopyPolicy) (BatchReplaceResult, error) {
	if !operation.Actor.CanEdit() {
		return BatchReplaceResult{}, domain.ErrForbidden
	}
	if len(rules) == 0 {
		return BatchReplaceResult{}, domain.NewValidationError("MISSING_REPLACEMENT_RULES", "至少需要一条替换规则")
	}
	result := BatchReplaceResult{CampaignID: campaignID, Changed: map[string]int{}, Violations: []domain.CopyViolation{}, AffectedKeys: []string{}}
	err := s.store.WithinTransaction(ctx, func(tx context.Context) error {
		campaign, err := s.store.GetCampaign(tx, campaignID)
		if err != nil {
			return err
		}
		if !campaign.IsEditable() {
			return fmt.Errorf("%w: campaign copy is locked", domain.ErrInvalidTransition)
		}
		for key, draft := range campaign.Variants {
			changedInDraft := 0
			for _, rule := range rules {
				fields := make(map[string]struct{}, len(rule.Fields))
				for _, field := range rule.Fields {
					fields[domain.NormalizeCode(field)] = struct{}{}
				}
				for field, value := range draft.CopyFields {
					if len(fields) > 0 {
						if _, selected := fields[field]; !selected {
							continue
						}
					}
					replaced, count := domain.ApplyReplacement(value, rule)
					if count == 0 {
						continue
					}
					draft.CopyFields[field] = replaced
					draft.Overrides["copy:"+field] = true
					changedInDraft += count
					result.Changed[key+":"+field] += count
				}
			}
			policy := policies[domain.NormalizeCode(draft.ChannelCode)]
			violations := policy.ValidateDraft(draft)
			if len(violations) > 0 {
				result.Violations = append(result.Violations, violations...)
			}
			if changedInDraft > 0 {
				draft.Revision++
				draft.UpdatedAt = s.clock.Now()
				draft.UpdatedBy = operation.Actor.ID
				campaign.Variants[key] = draft
				result.AffectedKeys = append(result.AffectedKeys, key)
			}
		}
		sort.Strings(result.AffectedKeys)
		if len(result.Violations) > 0 {
			result.RolledBack = true
			return domain.NewValidationError("COPY_POLICY_REJECTED", "替换结果未通过敏感词或长度校验")
		}
		campaign.UpdatedBy = operation.Actor.ID
		campaign.UpdatedAt = s.clock.Now()
		if err := s.store.UpdateCampaign(tx, campaign, expectedRevision); err != nil {
			return err
		}
		result.NewRevision = expectedRevision + 1
		event, err := domain.NewAuditEvent(operation.Actor, "copy.batch_replaced", "campaign", campaign.ID, operation.RequestID, nil, result, campaign.UpdatedAt)
		if err != nil {
			return err
		}
		return s.store.AppendAudit(tx, event)
	})
	if err != nil {
		return result, err
	}
	return result, nil
}
