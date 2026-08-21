package memory

import (
	"context"
	"sort"
	"strings"

	"github.com/wyw14/cry-074/internal/application"
	"github.com/wyw14/cry-074/internal/domain"
)

func (s *Store) CreateExportTask(ctx context.Context, task domain.ExportTask) error {
	unlock := s.writeLock(ctx)
	defer unlock()
	if existingID, exists := s.data(ctx).exportKeys[task.IdempotencyKey]; exists {
		if existingID == task.ID {
			return nil
		}
		return domain.ErrIdempotency
	}
	if _, exists := s.data(ctx).exports[task.ID]; exists {
		return domain.ErrConflict
	}
	s.data(ctx).exports[task.ID] = task
	s.data(ctx).exportKeys[task.IdempotencyKey] = task.ID
	return nil
}

func (s *Store) GetExportTask(ctx context.Context, id string) (domain.ExportTask, error) {
	unlock := s.readLock(ctx)
	defer unlock()
	task, exists := s.data(ctx).exports[id]
	if !exists {
		return domain.ExportTask{}, domain.ErrNotFound
	}
	return task, nil
}

func (s *Store) GetExportTaskByKey(ctx context.Context, key string) (domain.ExportTask, error) {
	unlock := s.readLock(ctx)
	defer unlock()
	id, exists := s.data(ctx).exportKeys[key]
	if !exists {
		return domain.ExportTask{}, domain.ErrNotFound
	}
	return s.data(ctx).exports[id], nil
}

func (s *Store) UpdateExportTask(ctx context.Context, task domain.ExportTask) error {
	unlock := s.writeLock(ctx)
	defer unlock()
	if _, exists := s.data(ctx).exports[task.ID]; !exists {
		return domain.ErrNotFound
	}
	s.data(ctx).exports[task.ID] = task
	return nil
}

func (s *Store) ListExportTasks(ctx context.Context, request application.PageRequest) (application.Page[domain.ExportTask], error) {
	unlock := s.readLock(ctx)
	defer unlock()
	request = request.Normalize(
		map[string]struct{}{"updated_at": {}, "created_at": {}, "state": {}},
		map[string]struct{}{"state": {}, "campaign_id": {}, "created_by": {}},
	)
	items := make([]domain.ExportTask, 0, len(s.data(ctx).exports))
	for _, task := range s.data(ctx).exports {
		if value := request.Filters["state"]; value != "" && string(task.State) != value {
			continue
		}
		if value := request.Filters["campaign_id"]; value != "" && task.CampaignID != value {
			continue
		}
		if value := request.Filters["created_by"]; value != "" && task.CreatedBy != value {
			continue
		}
		items = append(items, task)
	}
	sort.SliceStable(items, func(i, j int) bool {
		var less bool
		switch request.Sort {
		case "state":
			less = strings.Compare(string(items[i].State), string(items[j].State)) < 0
		case "created_at":
			less = items[i].CreatedAt.Before(items[j].CreatedAt)
		default:
			less = items[i].UpdatedAt.Before(items[j].UpdatedAt)
		}
		if request.Direction == "desc" {
			return !less
		}
		return less
	})
	return paginate(items, request), nil
}
