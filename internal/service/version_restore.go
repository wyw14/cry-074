package service

import (
	"context"
	"fmt"
	"strings"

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
		campaignID:       strings.TrimSpace(campaignID),
		snapshotID:       strings.TrimSpace(snapshotID),
		expectedRevision: expectedRevision,
		reason:           strings.TrimSpace(reason),
		operation:        operation,
	}
}

func (command restoreCommand) validate() error {
	if !command.operation.Actor.CanAdminister() {
		return domain.ErrForbidden
	}
	problems := make([]domain.FieldViolation, 0, 3)
	if command.campaignID == "" {
		problems = append(problems, domain.FieldViolation{Field: "campaign_id", Message: "专题不能为空"})
	}
	if command.snapshotID == "" {
		problems = append(problems, domain.FieldViolation{Field: "snapshot_id", Message: "快照不能为空"})
	}
	if len([]rune(command.reason)) < 4 {
		problems = append(problems, domain.FieldViolation{Field: "reason", Message: "恢复原因至少四个字符"})
	}
	if len(problems) != 0 {
		return domain.NewValidationError("RESTORE_INTENT_INVALID", "版本恢复请求无效", problems...)
	}
	return nil
}

type preparedRestore struct {
	previous domain.Campaign
	next     domain.Campaign
	source   domain.VersionSnapshot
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
	current, err := service.store.GetCampaign(ctx, command.campaignID)
	if err != nil {
		return preparedRestore{}, err
	}
	if current.Revision != command.expectedRevision {
		return preparedRestore{}, &domain.ConflictError{
			Resource: "campaign", Expected: command.expectedRevision, Actual: current.Revision,
		}
	}
	snapshot, err := service.store.GetSnapshot(ctx, command.snapshotID)
	if err != nil {
		return preparedRestore{}, err
	}
	if snapshot.CampaignID != current.ID {
		return preparedRestore{}, domain.NewValidationError("SNAPSHOT_CAMPAIGN_MISMATCH", "快照不属于当前专题")
	}
	archivedCopy, err := snapshot.DecodeCampaign()
	if err != nil {
		return preparedRestore{}, err
	}
	if archivedCopy.State == domain.CampaignFinalized || archivedCopy.State == domain.CampaignArchived {
		return preparedRestore{}, fmt.Errorf("%w: immutable snapshot must be derived, not restored in place", domain.ErrInvalidTransition)
	}
	restored := archivedCopy.Clone()
	restored.ID = current.ID
	restored.Code = current.Code
	restored.ParentVersionID = current.ParentVersionID
	restored.Revision = command.expectedRevision + 1
	restored.UpdatedBy = command.operation.Actor.ID
	restored.UpdatedAt = service.clock.Now()
	return preparedRestore{previous: current, next: restored, source: snapshot}, nil
}

func (service *VersionService) persistRestore(ctx context.Context, command restoreCommand, prepared preparedRestore) error {
	writeModel := prepared.next
	writeModel.Revision = command.expectedRevision
	if err := service.store.UpdateCampaign(ctx, writeModel, command.expectedRevision); err != nil {
		return err
	}
	event, err := domain.NewAuditEvent(
		command.operation.Actor,
		"version.restored",
		"campaign",
		command.campaignID,
		command.operation.RequestID,
		prepared.previous,
		prepared.next,
		prepared.next.UpdatedAt,
	)
	if err != nil {
		return err
	}
	event.Metadata = map[string]any{
		"snapshot_id":       prepared.source.ID,
		"snapshot_revision": prepared.source.Revision,
		"reason":            command.reason,
	}
	return service.store.AppendAudit(ctx, event)
}
