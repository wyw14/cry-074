package memory

import (
	"context"
	"sort"
	"time"

	"github.com/wyw14/cry-074/internal/application"
	"github.com/wyw14/cry-074/internal/domain"
)

func (s *Store) CreateSnapshot(ctx context.Context, snapshot domain.VersionSnapshot) error {
	unlock := s.writeLock(ctx)
	defer unlock()
	if _, exists := s.data(ctx).snapshots[snapshot.ID]; exists {
		return domain.ErrConflict
	}
	s.data(ctx).snapshots[snapshot.ID] = snapshot
	return nil
}

func (s *Store) GetSnapshot(ctx context.Context, id string) (domain.VersionSnapshot, error) {
	unlock := s.readLock(ctx)
	defer unlock()
	snapshot, exists := s.data(ctx).snapshots[id]
	if !exists {
		return domain.VersionSnapshot{}, domain.ErrNotFound
	}
	return snapshot, nil
}

func (s *Store) ListSnapshots(ctx context.Context, campaignID string) ([]domain.VersionSnapshot, error) {
	unlock := s.readLock(ctx)
	defer unlock()
	items := make([]domain.VersionSnapshot, 0)
	for _, snapshot := range s.data(ctx).snapshots {
		if snapshot.CampaignID == campaignID {
			items = append(items, snapshot)
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].CreatedAt.After(items[j].CreatedAt) })
	return items, nil
}

func (s *Store) AppendAudit(ctx context.Context, event domain.AuditEvent) error {
	unlock := s.writeLock(ctx)
	defer unlock()
	s.data(ctx).audits = append(s.data(ctx).audits, event)
	return nil
}

func (s *Store) ListAudit(ctx context.Context, resourceID string, request application.PageRequest) (application.Page[domain.AuditEvent], error) {
	unlock := s.readLock(ctx)
	defer unlock()
	request = request.Normalize(map[string]struct{}{"created_at": {}, "action": {}}, map[string]struct{}{"actor_id": {}, "action": {}})
	items := make([]domain.AuditEvent, 0)
	for _, event := range s.data(ctx).audits {
		if event.ResourceID != resourceID {
			continue
		}
		if actor := request.Filters["actor_id"]; actor != "" && event.ActorID != actor {
			continue
		}
		if action := request.Filters["action"]; action != "" && event.Action != action {
			continue
		}
		items = append(items, event)
	}
	sort.Slice(items, func(i, j int) bool {
		if request.Sort == "action" {
			return items[i].Action < items[j].Action
		}
		return items[i].CreatedAt.After(items[j].CreatedAt)
	})
	return paginate(items, request), nil
}

func (s *Store) SaveTodo(ctx context.Context, item domain.TodoItem) error {
	unlock := s.writeLock(ctx)
	defer unlock()
	s.data(ctx).todos[item.ID] = item
	return nil
}

func (s *Store) ListTodos(ctx context.Context, assigneeID string) ([]domain.TodoItem, error) {
	unlock := s.readLock(ctx)
	defer unlock()
	items := make([]domain.TodoItem, 0)
	for _, item := range s.data(ctx).todos {
		if item.AssigneeID == assigneeID && !item.Completed {
			items = append(items, item)
		}
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Priority == items[j].Priority {
			return items[i].DueAt.Before(items[j].DueAt)
		}
		return items[i].Priority > items[j].Priority
	})
	return items, nil
}

func (s *Store) SaveReminder(ctx context.Context, reminder domain.ReleaseReminder) error {
	unlock := s.writeLock(ctx)
	defer unlock()
	s.data(ctx).reminders[reminder.ID] = reminder
	return nil
}

func (s *Store) ListDueReminders(ctx context.Context, now time.Time) ([]domain.ReleaseReminder, error) {
	unlock := s.readLock(ctx)
	defer unlock()
	items := make([]domain.ReleaseReminder, 0)
	for _, reminder := range s.data(ctx).reminders {
		if reminder.Due(now) {
			items = append(items, reminder)
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].RemindAt.Before(items[j].RemindAt) })
	return items, nil
}
