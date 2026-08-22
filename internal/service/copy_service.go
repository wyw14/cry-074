package service

import (
	"context"
	"fmt"
	"sort"
	"time"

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

type replacementBatch struct {
	rules     []domain.ReplacementRule
	policies  map[string]domain.CopyPolicy
	result    BatchReplaceResult
	actorID   string
	changedAt time.Time
}

func newReplacementBatch(campaignID, actorID string, rules []domain.ReplacementRule, policies map[string]domain.CopyPolicy, changedAt time.Time) replacementBatch {
	return replacementBatch{
		rules: rules, policies: policies, actorID: actorID, changedAt: changedAt,
		result: BatchReplaceResult{
			CampaignID: campaignID, Changed: map[string]int{},
			Violations: []domain.CopyViolation{}, AffectedKeys: []string{},
		},
	}
}

// selectedReplacementFields normalizes the fields a rule targets. When the
// operator does not pick specific fields, the UI contract is to replace across
// every copy field, so an empty selection is represented as nil (matched by all
// fields) rather than an empty set (matched by none).
func selectedReplacementFields(rule domain.ReplacementRule) map[string]struct{} {
	fields := make(map[string]struct{}, len(rule.Fields))
	for _, field := range rule.Fields {
		if normalized := domain.NormalizeCode(field); normalized != "" {
			fields[normalized] = struct{}{}
		}
	}
	return fields
}

func (batch *replacementBatch) fieldSelected(fields map[string]struct{}, field string) bool {
	if len(fields) == 0 {
		return true
	}
	_, selected := fields[field]
	return selected
}

func (batch *replacementBatch) replaceDraft(key string, draft domain.ContentDraft) domain.ContentDraft {
	changedInDraft := 0
	for _, rule := range batch.rules {
		fields := selectedReplacementFields(rule)
		for field, value := range draft.CopyFields {
			if !batch.fieldSelected(fields, field) {
				continue
			}
			replaced, count := domain.ApplyReplacement(value, rule)
			if count == 0 {
				continue
			}
			draft.CopyFields[field] = replaced
			draft.Overrides["copy:"+field] = true
			changedInDraft += count
			batch.result.Changed[key+":"+field] += count
		}
	}
	policy := batch.policies[domain.NormalizeCode(draft.ChannelCode)]
	batch.result.Violations = append(batch.result.Violations, policy.ValidateDraft(draft)...)
	if changedInDraft == 0 {
		return draft
	}
	draft.Revision++
	draft.UpdatedAt = batch.changedAt
	draft.UpdatedBy = batch.actorID
	batch.result.AffectedKeys = append(batch.result.AffectedKeys, key)
	return draft
}

func (batch *replacementBatch) apply(campaign domain.Campaign) domain.Campaign {
	keys := make([]string, 0, len(campaign.Variants))
	for key := range campaign.Variants {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		campaign.Variants[key] = batch.replaceDraft(key, campaign.Variants[key])
	}
	sort.Strings(batch.result.AffectedKeys)
	campaign.UpdatedBy = batch.actorID
	campaign.UpdatedAt = batch.changedAt
	return campaign
}

func (s *CopyService) BatchReplace(ctx context.Context, operation Operation, campaignID string, expectedRevision int64, rules []domain.ReplacementRule, policies map[string]domain.CopyPolicy) (BatchReplaceResult, error) {
	if !operation.Actor.CanEdit() {
		return BatchReplaceResult{}, domain.ErrForbidden
	}
	if len(rules) == 0 {
		return BatchReplaceResult{}, domain.NewValidationError("MISSING_REPLACEMENT_RULES", "at least one replacement rule is required")
	}
	batch := newReplacementBatch(campaignID, operation.Actor.ID, rules, policies, s.clock.Now())
	err := s.store.WithinTransaction(ctx, func(tx context.Context) error {
		campaign, err := s.store.GetCampaign(tx, campaignID)
		if err != nil {
			return err
		}
		if !campaign.IsEditable() {
			return fmt.Errorf("%w: campaign copy is locked", domain.ErrInvalidTransition)
		}
		campaign = batch.apply(campaign)
		if len(batch.result.Violations) > 0 {
			batch.result.RolledBack = true
			return domain.NewValidationError("COPY_POLICY_REJECTED", "replacement violates copy policy")
		}
		if err := s.store.UpdateCampaign(tx, campaign, expectedRevision); err != nil {
			return err
		}
		batch.result.NewRevision = expectedRevision + 1
		event, err := domain.NewAuditEvent(operation.Actor, "copy.batch_replaced", "campaign", campaign.ID, operation.RequestID, nil, batch.result, campaign.UpdatedAt)
		if err != nil {
			return err
		}
		return s.store.AppendAudit(tx, event)
	})
	if err != nil {
		return batch.result, err
	}
	return batch.result, nil
}
