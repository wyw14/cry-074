package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/wyw14/cry-074/internal/domain"
)

type restoreCommand struct {
	campaignID       string
	snapshotID       string
	expectedRevision int64
	reason           string
	operation        Operation
}

func newRestoreCommand(operation Operation, campaignID, snapshotID string, expectedRevision int64, reason string) restoreCommand {
	return restoreCommand{
		campaignID: strings.TrimSpace(campaignID), snapshotID: strings.TrimSpace(snapshotID),
		expectedRevision: expectedRevision, reason: strings.TrimSpace(reason), operation: operation,
	}
}

func (command restoreCommand) validate() error {
	if !command.operation.Actor.CanAdminister() {
		return domain.ErrForbidden
	}
	problems := make([]domain.FieldViolation, 0, 3)
	if command.campaignID == "" {
		problems = append(problems, domain.FieldViolation{Field: "campaign_id", Message: "campaign is required"})
	}
	if command.snapshotID == "" {
		problems = append(problems, domain.FieldViolation{Field: "snapshot_id", Message: "snapshot is required"})
	}
	if len([]rune(command.reason)) < 4 {
		problems = append(problems, domain.FieldViolation{Field: "reason", Message: "restore reason must have at least four characters"})
	}
	if len(problems) != 0 {
		return domain.NewValidationError("RESTORE_INTENT_INVALID", "restore request is invalid", problems...)
	}
	return nil
}

type preparedRestore struct {
	previous domain.Campaign
	next     domain.Campaign
	source   domain.VersionSnapshot
}

type restoreCandidate struct {
	current  domain.Campaign
	snapshot domain.VersionSnapshot
	archived domain.Campaign
}

func validateRestoreRevision(current domain.Campaign, expectedRevision int64) error {
	if current.Revision == expectedRevision {
		return nil
	}
	return &domain.ConflictError{Resource: "campaign", Expected: expectedRevision, Actual: current.Revision}
}

func decodeRestoreCandidate(current domain.Campaign, snapshot domain.VersionSnapshot) (restoreCandidate, error) {
	archived, err := snapshot.DecodeCampaign()
	if err != nil {
		return restoreCandidate{}, err
	}
	if archived.State == domain.CampaignFinalized || archived.State == domain.CampaignArchived {
		return restoreCandidate{}, fmt.Errorf("%w: immutable snapshot must be derived, not restored in place", domain.ErrInvalidTransition)
	}
	return restoreCandidate{current: current, snapshot: snapshot, archived: archived}, nil
}

func materializeRestore(candidate restoreCandidate, command restoreCommand, restoredAt time.Time) preparedRestore {
	restored := candidate.archived.Clone()
	restored.ID = candidate.current.ID
	restored.Code = candidate.current.Code
	restored.ParentVersionID = candidate.current.ParentVersionID
	restored.Revision = command.expectedRevision + 1
	restored.UpdatedBy = command.operation.Actor.ID
	restored.UpdatedAt = restoredAt
	return preparedRestore{previous: candidate.current, next: restored, source: candidate.snapshot}
}

func (service *VersionService) loadRestoreCandidate(ctx context.Context, command restoreCommand) (restoreCandidate, error) {
	current, err := service.store.GetCampaign(ctx, command.campaignID)
	if err != nil {
		return restoreCandidate{}, err
	}
	if err := validateRestoreRevision(current, command.expectedRevision); err != nil {
		return restoreCandidate{}, err
	}
	snapshot, err := service.store.GetSnapshot(ctx, command.snapshotID)
	if err != nil {
		return restoreCandidate{}, err
	}
	if snapshot.CampaignID != command.campaignID {
		return restoreCandidate{}, domain.ErrNotFound
	}
	return decodeRestoreCandidate(current, snapshot)
}

func (service *VersionService) Restore(ctx context.Context, operation Operation, campaignID, snapshotID string, expectedRevision int64, reason string) (domain.Campaign, error) {
	command := newRestoreCommand(operation, campaignID, snapshotID, expectedRevision, reason)
	if err := command.validate(); err != nil {
		return domain.Campaign{}, err
	}
	var result domain.Campaign
	err := service.store.WithinTransaction(ctx, func(transaction context.Context) error {
		prepared, err := service.prepareRestore(transaction, command)
		if err != nil {
			return err
		}
		if err := service.persistRestore(transaction, command, prepared); err != nil {
			return err
		}
		result = prepared.next
		return nil
	})
	if err != nil {
		return domain.Campaign{}, err
	}
	return result, nil
}

func (service *VersionService) prepareRestore(ctx context.Context, command restoreCommand) (preparedRestore, error) {
	candidate, err := service.loadRestoreCandidate(ctx, command)
	if err != nil {
		return preparedRestore{}, err
	}
	return materializeRestore(candidate, command, service.clock.Now()), nil
}

func (service *VersionService) persistRestore(ctx context.Context, command restoreCommand, prepared preparedRestore) error {
	writeModel := prepared.next
	writeModel.Revision = command.expectedRevision
	if err := service.store.UpdateCampaign(ctx, writeModel, command.expectedRevision); err != nil {
		return err
	}
	event, err := domain.NewAuditEvent(
		command.operation.Actor, "version.restored", "campaign", command.campaignID,
		command.operation.RequestID, prepared.previous, prepared.next, prepared.next.UpdatedAt,
	)
	if err != nil {
		return err
	}
	event.Metadata = map[string]any{
		"snapshot_id": prepared.source.ID, "snapshot_revision": prepared.source.Revision, "reason": command.reason,
	}
	return service.store.AppendAudit(ctx, event)
}
