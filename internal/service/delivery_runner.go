package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/wyw14/cry-074/internal/application"
	"github.com/wyw14/cry-074/internal/domain"
)

type deliveryRun struct {
	task       domain.ExportTask
	inspection deliveryInspection
	files      []application.PackageFile
}

type deliveryStage struct {
	code  string
	apply func(context.Context, *deliveryRun) error
}

func (s *ExportService) Process(ctx context.Context, taskID string) (domain.ExportTask, error) {
	task, err := s.store.GetExportTask(ctx, taskID)
	if err != nil {
		return domain.ExportTask{}, err
	}
	if task.State != domain.ExportQueued && task.State != domain.ExportFailed {
		return domain.ExportTask{}, fmt.Errorf("%w: export task is %s", domain.ErrInvalidTransition, task.State)
	}
	run := deliveryRun{task: task}
	stages := []deliveryStage{
		{code: "VALIDATION_ERROR", apply: s.beginInspection},
		{code: "RESOURCE_VALIDATION_FAILED", apply: s.requireCompleteResources},
		{code: "PACKAGE_MANIFEST_FAILED", apply: s.preparePackage},
		{code: "PACKAGE_WRITE_FAILED", apply: s.writePackage},
		{code: "CALLBACK_OUTBOX_FAILED", apply: s.completeDelivery},
	}
	for _, stage := range stages {
		if err := stage.apply(ctx, &run); err != nil {
			return s.failTask(ctx, run.task, stage.code, err)
		}
	}
	return run.task, nil
}

func (s *ExportService) beginInspection(ctx context.Context, run *deliveryRun) error {
	if err := s.moveTask(ctx, &run.task, domain.ExportValidating); err != nil {
		return err
	}
	inspection, err := s.inspectDelivery(ctx, run.task)
	if err == nil {
		inspection.result.Sort()
		run.inspection = inspection
	}
	return err
}

func (s *ExportService) requireCompleteResources(_ context.Context, run *deliveryRun) error {
	if run.inspection.result.Valid() {
		return nil
	}
	payload, err := json.Marshal(run.inspection.result.Issues)
	if err != nil {
		return err
	}
	return errors.New(string(payload))
}

func (s *ExportService) preparePackage(ctx context.Context, run *deliveryRun) error {
	if err := s.moveTask(ctx, &run.task, domain.ExportPackaging); err != nil {
		return err
	}
	files, err := packageFilesFromInspection(run.inspection, run.task)
	if err == nil {
		run.files = files
	}
	return err
}

func (s *ExportService) writePackage(ctx context.Context, run *deliveryRun) error {
	path, checksum, err := s.packages.Write(ctx, run.task, run.files)
	if err != nil {
		return err
	}
	run.task.PackagePath, run.task.PackageSHA256 = path, checksum
	run.task.FailureCode, run.task.FailureMessage = "", ""
	return nil
}

func (s *ExportService) completeDelivery(ctx context.Context, run *deliveryRun) error {
	if err := s.moveTask(ctx, &run.task, domain.ExportCompleted); err != nil {
		return err
	}
	if s.callback == nil {
		return nil
	}
	return s.callback.Publish(ctx, application.CallbackEvent{
		Topic: "export.completed", ResourceID: run.task.ID, OccurredAt: run.task.UpdatedAt,
		Payload: map[string]any{"campaign_id": run.task.CampaignID, "package_sha256": run.task.PackageSHA256, "format": run.task.Format},
	})
}

func (s *ExportService) moveTask(ctx context.Context, task *domain.ExportTask, next domain.ExportState) error {
	task.State, task.UpdatedAt = next, s.clock.Now()
	return s.store.UpdateExportTask(ctx, *task)
}

func (s *ExportService) failTask(ctx context.Context, task domain.ExportTask, code string, cause error) (domain.ExportTask, error) {
	task.State, task.FailureCode, task.FailureMessage = domain.ExportFailed, code, cause.Error()
	task.UpdatedAt = s.clock.Now()
	if persistErr := s.store.UpdateExportTask(ctx, task); persistErr != nil {
		return task, errors.Join(cause, persistErr)
	}
	return task, cause
}

func packageFilesFromInspection(inspection deliveryInspection, task domain.ExportTask) ([]application.PackageFile, error) {
	manifest, err := json.MarshalIndent(map[string]any{
		"campaign_id": inspection.campaign.ID, "revision": inspection.campaign.Revision,
		"channels": task.Channels, "format": task.Format, "created_at": task.CreatedAt,
	}, "", "  ")
	if err != nil {
		return nil, err
	}
	files := []application.PackageFile{{Path: "manifest.json", Content: manifest}}
	for _, channel := range inspection.channels {
		for _, draft := range channel.drafts {
			payload, err := json.MarshalIndent(draft, "", "  ")
			if err != nil {
				return nil, err
			}
			name := strings.ReplaceAll(draft.Key(), ":", "-")
			files = append(files, application.PackageFile{Path: "content/" + name + ".json", Content: payload})
		}
	}
	sort.Slice(files[1:], func(i, j int) bool { return files[i+1].Path < files[j+1].Path })
	return files, nil
}
