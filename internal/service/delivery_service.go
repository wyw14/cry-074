package service

import (
	"context"
	"errors"
	"sort"
	"strings"

	"github.com/wyw14/cry-074/internal/application"
	"github.com/wyw14/cry-074/internal/domain"
)

type ExportService struct {
	store    application.Store
	clock    application.Clock
	packages application.PackageWriter
	callback application.CallbackPublisher
}

func NewExportService(store application.Store, clock application.Clock, packages application.PackageWriter, callbacks ...application.CallbackPublisher) *ExportService {
	service := &ExportService{store: store, clock: clock, packages: packages}
	if len(callbacks) != 0 {
		service.callback = callbacks[0]
	}
	return service
}

type CreateExportInput struct {
	CampaignID     string
	CampaignRev    int64
	Channels       []string
	Format         string
	Preset         domain.CompressionPreset
	IdempotencyKey string
}

func (s *ExportService) Create(ctx context.Context, operation Operation, input CreateExportInput) (domain.ExportTask, error) {
	if !operation.Actor.CanEdit() {
		return domain.ExportTask{}, domain.ErrForbidden
	}
	if previous, found, err := s.findExportRequest(ctx, input.IdempotencyKey); err != nil {
		return domain.ExportTask{}, err
	} else if found {
		return previous, nil
	}
	now := s.clock.Now()
	task := domain.ExportTask{
		ID: domain.NewID("export"), CampaignID: input.CampaignID, CampaignRev: input.CampaignRev,
		Channels: normalizeChannelSet(input.Channels), Format: domain.NormalizeCode(input.Format),
		Preset: input.Preset, State: domain.ExportQueued, IdempotencyKey: strings.TrimSpace(input.IdempotencyKey),
		CreatedBy: operation.Actor.ID, CreatedAt: now, UpdatedAt: now,
	}
	if err := task.Validate(); err != nil {
		return domain.ExportTask{}, err
	}
	if err := s.store.CreateExportTask(ctx, task); err != nil {
		return domain.ExportTask{}, err
	}
	return task, nil
}

func (s *ExportService) findExportRequest(ctx context.Context, key string) (domain.ExportTask, bool, error) {
	if strings.TrimSpace(key) == "" {
		return domain.ExportTask{}, false, nil
	}
	existing, err := s.store.GetExportTaskByKey(ctx, key)
	switch {
	case err == nil:
		return existing, true, nil
	case errors.Is(err, domain.ErrNotFound):
		return domain.ExportTask{}, false, nil
	default:
		return domain.ExportTask{}, false, err
	}
}

func (s *ExportService) List(ctx context.Context, page application.PageRequest) (application.Page[domain.ExportTask], error) {
	return s.store.ListExportTasks(ctx, page)
}

func normalizeChannelSet(values []string) []string {
	set := make(map[string]struct{}, len(values))
	for _, value := range values {
		if normalized := domain.NormalizeCode(value); normalized != "" {
			set[normalized] = struct{}{}
		}
	}
	result := make([]string, 0, len(set))
	for value := range set {
		result = append(result, value)
	}
	sort.Strings(result)
	return result
}
