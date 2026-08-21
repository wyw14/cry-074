package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/wyw14/cry-074/internal/application"
	"github.com/wyw14/cry-074/internal/domain"
)

func (s *Store) CreateSnapshot(ctx context.Context, snapshot domain.VersionSnapshot) error {
	payload, err := json.Marshal(snapshot)
	if err != nil {
		return err
	}
	_, err = s.exec(ctx).Exec(ctx, `INSERT INTO version_snapshots (id,campaign_id,revision,checksum,payload,created_at) VALUES ($1,$2,$3,$4,$5,$6)`,
		snapshot.ID, snapshot.CampaignID, snapshot.Revision, snapshot.Checksum, payload, snapshot.CreatedAt)
	if uniqueViolation(err) {
		return domain.ErrConflict
	}
	return err
}

func (s *Store) GetSnapshot(ctx context.Context, id string) (domain.VersionSnapshot, error) {
	var payload []byte
	err := s.exec(ctx).QueryRow(ctx, `SELECT payload FROM version_snapshots WHERE id=$1`, id).Scan(&payload)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.VersionSnapshot{}, domain.ErrNotFound
	}
	var snapshot domain.VersionSnapshot
	if err != nil {
		return snapshot, err
	}
	return snapshot, json.Unmarshal(payload, &snapshot)
}

func (s *Store) ListSnapshots(ctx context.Context, campaignID string) ([]domain.VersionSnapshot, error) {
	rows, err := s.exec(ctx).Query(ctx, `SELECT payload FROM version_snapshots WHERE campaign_id=$1 ORDER BY created_at DESC,id`, campaignID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []domain.VersionSnapshot{}
	for rows.Next() {
		var payload []byte
		var item domain.VersionSnapshot
		if err := rows.Scan(&payload); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(payload, &item); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) AppendAudit(ctx context.Context, event domain.AuditEvent) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}
	_, err = s.exec(ctx).Exec(ctx, `INSERT INTO audit_events (id,actor_id,action,resource,resource_id,request_id,payload,created_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
		event.ID, event.ActorID, event.Action, event.Resource, event.ResourceID, event.RequestID, payload, event.CreatedAt)
	return err
}

func (s *Store) ListAudit(ctx context.Context, resourceID string, request application.PageRequest) (application.Page[domain.AuditEvent], error) {
	request = request.Normalize(map[string]struct{}{"created_at": {}, "action": {}}, map[string]struct{}{"actor_id": {}, "action": {}})
	conditions := []string{"resource_id=$1"}
	args := []any{resourceID}
	if value := request.Filters["actor_id"]; value != "" {
		args = append(args, value)
		conditions = append(conditions, fmt.Sprintf("actor_id=$%d", len(args)))
	}
	if value := request.Filters["action"]; value != "" {
		args = append(args, value)
		conditions = append(conditions, fmt.Sprintf("action=$%d", len(args)))
	}
	where := stringsJoin(conditions, " AND ")
	var total int
	if err := s.exec(ctx).QueryRow(ctx, `SELECT count(*) FROM audit_events WHERE `+where, args...).Scan(&total); err != nil {
		return application.Page[domain.AuditEvent]{}, err
	}
	order := "created_at DESC"
	if request.Sort == "action" {
		order = "action ASC"
	}
	args = append(args, request.PageSize, (request.Page-1)*request.PageSize)
	rows, err := s.exec(ctx).Query(ctx, fmt.Sprintf(`SELECT payload FROM audit_events WHERE %s ORDER BY %s,id LIMIT $%d OFFSET $%d`, where, order, len(args)-1, len(args)), args...)
	if err != nil {
		return application.Page[domain.AuditEvent]{}, err
	}
	defer rows.Close()
	items := []domain.AuditEvent{}
	for rows.Next() {
		var payload []byte
		var item domain.AuditEvent
		if err := rows.Scan(&payload); err != nil {
			return application.Page[domain.AuditEvent]{}, err
		}
		if err := json.Unmarshal(payload, &item); err != nil {
			return application.Page[domain.AuditEvent]{}, err
		}
		items = append(items, item)
	}
	pages := 0
	if total > 0 {
		pages = (total + request.PageSize - 1) / request.PageSize
	}
	return application.Page[domain.AuditEvent]{Items: items, Page: request.Page, PageSize: request.PageSize, TotalItems: total, TotalPages: pages}, rows.Err()
}

func (s *Store) SaveTodo(ctx context.Context, item domain.TodoItem) error {
	payload, err := json.Marshal(item)
	if err != nil {
		return err
	}
	_, err = s.exec(ctx).Exec(ctx, `INSERT INTO todos (id,assignee_id,completed,due_at,payload) VALUES ($1,$2,$3,$4,$5) ON CONFLICT (id) DO UPDATE SET assignee_id=EXCLUDED.assignee_id,completed=EXCLUDED.completed,due_at=EXCLUDED.due_at,payload=EXCLUDED.payload`,
		item.ID, item.AssigneeID, item.Completed, item.DueAt, payload)
	return err
}

func (s *Store) ListTodos(ctx context.Context, assigneeID string) ([]domain.TodoItem, error) {
	rows, err := s.exec(ctx).Query(ctx, `SELECT payload FROM todos WHERE assignee_id=$1 AND completed=false ORDER BY due_at,id`, assigneeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []domain.TodoItem{}
	for rows.Next() {
		var payload []byte
		var item domain.TodoItem
		if err := rows.Scan(&payload); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(payload, &item); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) SaveReminder(ctx context.Context, reminder domain.ReleaseReminder) error {
	payload, err := json.Marshal(reminder)
	if err != nil {
		return err
	}
	_, err = s.exec(ctx).Exec(ctx, `INSERT INTO release_reminders (id,campaign_id,recipient,remind_at,release_at,sent_at,payload) VALUES ($1,$2,$3,$4,$5,$6,$7) ON CONFLICT (id) DO UPDATE SET remind_at=EXCLUDED.remind_at,release_at=EXCLUDED.release_at,sent_at=EXCLUDED.sent_at,payload=EXCLUDED.payload`,
		reminder.ID, reminder.CampaignID, reminder.Recipient, reminder.RemindAt, reminder.ReleaseAt, nullableTime(reminder.SentAt), payload)
	return err
}

func (s *Store) ListDueReminders(ctx context.Context, now time.Time) ([]domain.ReleaseReminder, error) {
	rows, err := s.exec(ctx).Query(ctx, `SELECT payload FROM release_reminders WHERE sent_at IS NULL AND remind_at <= $1 AND release_at > $1 ORDER BY remind_at,id`, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []domain.ReleaseReminder{}
	for rows.Next() {
		var payload []byte
		var item domain.ReleaseReminder
		if err := rows.Scan(&payload); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(payload, &item); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func nullableTime(value time.Time) any {
	if value.IsZero() {
		return nil
	}
	return value
}
