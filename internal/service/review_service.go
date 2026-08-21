package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/wyw14/cry-074/internal/application"
	"github.com/wyw14/cry-074/internal/domain"
)

type ReviewService struct {
	store    application.Store
	clock    application.Clock
	checksum application.Checksummer
	notifier application.Notifier
}

func NewReviewService(store application.Store, clock application.Clock, checksum application.Checksummer, notifier application.Notifier) *ReviewService {
	return &ReviewService{store: store, clock: clock, checksum: checksum, notifier: notifier}
}

func (s *ReviewService) Transition(ctx context.Context, operation Operation, campaignID string, expectedRevision int64, action domain.ReviewAction, comment string) (domain.ReviewDecision, error) {
	if err := operation.Validate(); err != nil {
		return domain.ReviewDecision{}, err
	}
	if err := domain.ValidateReviewPermission(operation.Actor, action); err != nil {
		return domain.ReviewDecision{}, err
	}
	if err := domain.ValidateReviewComment(action, comment); err != nil {
		return domain.ReviewDecision{}, err
	}
	decision := domain.ReviewDecision{}
	err := s.store.WithinTransaction(ctx, func(tx context.Context) error {
		campaign, err := s.store.GetCampaign(tx, campaignID)
		if err != nil {
			return err
		}
		if campaign.Revision != expectedRevision {
			return &domain.ConflictError{Resource: "campaign", Expected: expectedRevision, Actual: campaign.Revision}
		}
		next, err := domain.NextCampaignState(campaign.State, action)
		if err != nil {
			return err
		}
		before := campaign.Clone()
		now := s.clock.Now()
		campaign.State = next
		campaign.UpdatedBy = operation.Actor.ID
		campaign.UpdatedAt = now
		if next == domain.CampaignFinalized {
			campaign.FinalizedAt = &now
		}
		if err := s.store.UpdateCampaign(tx, campaign, expectedRevision); err != nil {
			return err
		}
		campaign.Revision = expectedRevision + 1
		decision = domain.ReviewDecision{
			ID: domain.NewID("decision"), CampaignID: campaign.ID, Action: action, FromState: before.State,
			ToState: next, ActorID: operation.Actor.ID, Comment: comment, Revision: campaign.Revision, CreatedAt: now,
		}
		if next == domain.CampaignFinalized {
			payload, err := json.Marshal(campaign)
			if err != nil {
				return err
			}
			snapshot, err := domain.NewVersionSnapshot(campaign, "review finalized", operation.Actor.ID, s.checksum.Bytes(payload), now)
			if err != nil {
				return err
			}
			if err := s.store.CreateSnapshot(tx, snapshot); err != nil {
				return err
			}
		}
		if next == domain.CampaignReturned {
			if err := s.store.SaveTodo(tx, domain.TodoItem{
				ID: domain.NewID("todo"), Kind: domain.TodoRevise, CampaignID: campaign.ID, AssigneeID: campaign.UpdatedBy,
				Title: "专题被退回，请按审核意见调整", DueAt: now.Add(48 * time.Hour), Priority: 80,
			}); err != nil {
				return err
			}
		}
		event, err := domain.NewAuditEvent(operation.Actor, "review."+string(action), "campaign", campaign.ID, operation.RequestID, before, campaign, now)
		if err != nil {
			return err
		}
		return s.store.AppendAudit(tx, event)
	})
	if err != nil {
		return domain.ReviewDecision{}, err
	}
	if s.notifier != nil {
		_ = s.notifier.Notify(ctx, application.Notification{
			Recipient: decision.ActorID, Kind: "review_transition", Subject: "专题状态已更新",
			Body:     fmt.Sprintf("专题 %s 已从 %s 变更为 %s", decision.CampaignID, decision.FromState, decision.ToState),
			Metadata: map[string]any{"decision_id": decision.ID},
		})
	}
	return decision, nil
}
