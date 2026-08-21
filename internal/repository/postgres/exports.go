package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/wyw14/cry-074/internal/application"
	"github.com/wyw14/cry-074/internal/domain"
)

func (s *Store) CreateExportTask(ctx context.Context, task domain.ExportTask) error {
	payload, err := json.Marshal(task)
	if err != nil {
		return err
	}
	_, err = s.exec(ctx).Exec(ctx, `INSERT INTO export_tasks (id,campaign_id,state,idempotency_key,payload,created_at,updated_at) VALUES ($1,$2,$3,$4,$5,$6,$7)`,
		task.ID, task.CampaignID, task.State, task.IdempotencyKey, payload, task.CreatedAt, task.UpdatedAt)
	if uniqueViolation(err) {
		return domain.ErrIdempotency
	}
	return err
}

func (s *Store) GetExportTask(ctx context.Context, id string) (domain.ExportTask, error) {
	return s.getExportTask(ctx, `SELECT payload FROM export_tasks WHERE id=$1`, id)
}

func (s *Store) GetExportTaskByKey(ctx context.Context, key string) (domain.ExportTask, error) {
	return s.getExportTask(ctx, `SELECT payload FROM export_tasks WHERE idempotency_key=$1`, key)
}

func (s *Store) getExportTask(ctx context.Context, query string, value any) (domain.ExportTask, error) {
	var payload []byte
	err := s.exec(ctx).QueryRow(ctx, query, value).Scan(&payload)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ExportTask{}, domain.ErrNotFound
	}
	var task domain.ExportTask
	if err != nil {
		return task, err
	}
	return task, json.Unmarshal(payload, &task)
}

func (s *Store) UpdateExportTask(ctx context.Context, task domain.ExportTask) error {
	payload, err := json.Marshal(task)
	if err != nil {
		return err
	}
	tag, err := s.exec(ctx).Exec(ctx, `UPDATE export_tasks SET state=$2,payload=$3,updated_at=$4 WHERE id=$1`, task.ID, task.State, payload, task.UpdatedAt)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (s *Store) ListExportTasks(ctx context.Context, request application.PageRequest) (application.Page[domain.ExportTask], error) {
	request = request.Normalize(map[string]struct{}{"updated_at": {}, "created_at": {}, "state": {}}, map[string]struct{}{"state": {}, "campaign_id": {}, "created_by": {}})
	conditions := []string{"TRUE"}
	args := []any{}
	if value := request.Filters["state"]; value != "" {
		args = append(args, value)
		conditions = append(conditions, fmt.Sprintf("state=$%d", len(args)))
	}
	if value := request.Filters["campaign_id"]; value != "" {
		args = append(args, value)
		conditions = append(conditions, fmt.Sprintf("campaign_id=$%d", len(args)))
	}
	if value := request.Filters["created_by"]; value != "" {
		args = append(args, value)
		conditions = append(conditions, fmt.Sprintf("payload->>'created_by'=$%d", len(args)))
	}
	where := stringsJoin(conditions, " AND ")
	var total int
	if err := s.exec(ctx).QueryRow(ctx, `SELECT count(*) FROM export_tasks WHERE `+where, args...).Scan(&total); err != nil {
		return application.Page[domain.ExportTask]{}, err
	}
	order := map[string]string{"updated_at": "updated_at", "created_at": "created_at", "state": "state"}[request.Sort]
	direction := "DESC"
	if request.Direction == "asc" {
		direction = "ASC"
	}
	args = append(args, request.PageSize, (request.Page-1)*request.PageSize)
	query := fmt.Sprintf(`SELECT payload FROM export_tasks WHERE %s ORDER BY %s %s,id LIMIT $%d OFFSET $%d`, where, order, direction, len(args)-1, len(args))
	rows, err := s.exec(ctx).Query(ctx, query, args...)
	if err != nil {
		return application.Page[domain.ExportTask]{}, err
	}
	defer rows.Close()
	items := []domain.ExportTask{}
	for rows.Next() {
		var payload []byte
		var task domain.ExportTask
		if err := rows.Scan(&payload); err != nil {
			return application.Page[domain.ExportTask]{}, err
		}
		if err := json.Unmarshal(payload, &task); err != nil {
			return application.Page[domain.ExportTask]{}, err
		}
		items = append(items, task)
	}
	pages := 0
	if total > 0 {
		pages = (total + request.PageSize - 1) / request.PageSize
	}
	return application.Page[domain.ExportTask]{Items: items, Page: request.Page, PageSize: request.PageSize, TotalItems: total, TotalPages: pages}, rows.Err()
}

func stringsJoin(values []string, separator string) string {
	result := ""
	for index, value := range values {
		if index > 0 {
			result += separator
		}
		result += value
	}
	return result
}
