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

type reviewTransitionPlan struct {
	before   domain.Campaign
	after    domain.Campaign
	decision domain.ReviewDecision
	action   domain.ReviewAction
	comment  string
	now      time.Time
}

func prepareReviewTransition(campaign domain.Campaign, operation Operation, expectedRevision int64, action domain.ReviewAction, comment string, now time.Time) (reviewTransitionPlan, error) {
	if campaign.Revision != expectedRevision {
		return reviewTransitionPlan{}, &domain.ConflictError{Resource: "campaign", Expected: expectedRevision, Actual: campaign.Revision}
	}
	next, err := domain.NextCampaignState(campaign.State, action)
	if err != nil {
		return reviewTransitionPlan{}, err
	}
	before := campaign.Clone()
	after := campaign.Clone()
	after.State = next
	after.UpdatedBy = operation.Actor.ID
	after.UpdatedAt = now
	if next == domain.CampaignFinalized {
		after.FinalizedAt = &now
	}
	decision := domain.ReviewDecision{
		ID: domain.NewID("decision"), CampaignID: after.ID, Action: action,
		FromState: before.State, ToState: next, ActorID: operation.Actor.ID,
		Comment: comment, Revision: expectedRevision + 1, CreatedAt: now,
	}
	return reviewTransitionPlan{before: before, after: after, decision: decision, action: action, comment: comment, now: now}, nil
}

func (s *ReviewService) persistReviewTransition(ctx context.Context, operation Operation, expectedRevision int64, plan reviewTransitionPlan) error {
	writeModel := plan.after.Clone()
	writeModel.Revision = expectedRevision
	if err := s.store.UpdateCampaign(ctx, writeModel, expectedRevision); err != nil {
		return err
	}
	plan.after.Revision = expectedRevision + 1
	if plan.after.State == domain.CampaignFinalized {
		payload, err := json.Marshal(plan.before)
		if err != nil {
			return err
		}
		snapshot, err := domain.NewVersionSnapshot(plan.before, "review finalized", operation.Actor.ID, s.checksum.Bytes(payload), plan.now)
		if err != nil {
			return err
		}
		if err := s.store.CreateSnapshot(ctx, snapshot); err != nil {
			return err
		}
	}
	if plan.after.State == domain.CampaignReturned {
		if err := s.store.SaveTodo(ctx, domain.TodoItem{
			ID: domain.NewID("todo"), Kind: domain.TodoRevise, CampaignID: plan.after.ID,
			AssigneeID: plan.after.UpdatedBy, Title: "Campaign returned for revision",
			DueAt: plan.now.Add(48 * time.Hour), Priority: 80,
		}); err != nil {
			return err
		}
	}
	event, err := domain.NewAuditEvent(operation.Actor, "review."+string(plan.action), "campaign", plan.after.ID, operation.RequestID, plan.before, plan.after, plan.now)
	if err != nil {
		return err
	}
	return s.store.AppendAudit(ctx, event)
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
	var plan reviewTransitionPlan
	err := s.store.WithinTransaction(ctx, func(tx context.Context) error {
		campaign, err := s.store.GetCampaign(tx, campaignID)
		if err != nil {
			return err
		}
		plan, err = prepareReviewTransition(campaign, operation, expectedRevision, action, comment, s.clock.Now())
		if err != nil {
			return err
		}
		return s.persistReviewTransition(tx, operation, expectedRevision, plan)
	})
	if err != nil {
		return domain.ReviewDecision{}, err
	}
	if s.notifier != nil {
		_ = s.notifier.Notify(ctx, application.Notification{
			Recipient: plan.decision.ActorID, Kind: "review_transition", Subject: "Campaign state updated",
			Body:     fmt.Sprintf("Campaign %s changed from %s to %s", plan.decision.CampaignID, plan.decision.FromState, plan.decision.ToState),
			Metadata: map[string]any{"decision_id": plan.decision.ID},
		})
	}
	return plan.decision, nil
}
