package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/wyw14/cry-074/internal/application"
	"github.com/wyw14/cry-074/internal/domain"
)

func (s *Store) CreateCampaign(ctx context.Context, campaign domain.Campaign, idempotencyKey string) error {
	payload, err := json.Marshal(campaign)
	if err != nil {
		return fmt.Errorf("marshal campaign: %w", err)
	}
	_, err = s.exec(ctx).Exec(ctx, `
		INSERT INTO campaigns (id, code, name, state, revision, owner_id, window_start, window_end, payload, idempotency_key, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
		campaign.ID, domain.NormalizeCode(campaign.Code), campaign.Name, campaign.State, campaign.Revision,
		campaign.UpdatedBy, campaign.Window.StartsAt, campaign.Window.EndsAt, payload, idempotencyKey, campaign.CreatedAt, campaign.UpdatedAt,
	)
	if uniqueViolation(err) {
		return domain.ErrConflict
	}
	return err
}

func (s *Store) GetCampaign(ctx context.Context, id string) (domain.Campaign, error) {
	var payload []byte
	err := s.exec(ctx).QueryRow(ctx, `SELECT payload FROM campaigns WHERE id=$1`, id).Scan(&payload)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Campaign{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Campaign{}, err
	}
	return decodeCampaign(payload)
}

func (s *Store) GetCampaignByCode(ctx context.Context, code string) (domain.Campaign, error) {
	var payload []byte
	err := s.exec(ctx).QueryRow(ctx, `SELECT payload FROM campaigns WHERE code=$1`, domain.NormalizeCode(code)).Scan(&payload)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Campaign{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Campaign{}, err
	}
	return decodeCampaign(payload)
}

func (s *Store) UpdateCampaign(ctx context.Context, campaign domain.Campaign, expectedRevision int64) error {
	campaign.Revision = expectedRevision + 1
	payload, err := json.Marshal(campaign)
	if err != nil {
		return fmt.Errorf("marshal campaign: %w", err)
	}
	tag, err := s.exec(ctx).Exec(ctx, `
		UPDATE campaigns SET code=$2,name=$3,state=$4,revision=$5,owner_id=$6,window_start=$7,window_end=$8,payload=$9,updated_at=$10
		WHERE id=$1 AND revision=$11`, campaign.ID, domain.NormalizeCode(campaign.Code), campaign.Name, campaign.State,
		campaign.Revision, campaign.UpdatedBy, campaign.Window.StartsAt, campaign.Window.EndsAt, payload, campaign.UpdatedAt, expectedRevision,
	)
	if uniqueViolation(err) {
		return domain.ErrConflict
	}
	if serializationFailure(err) {
		return domain.ErrRevisionConflict
	}
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		var actual int64
		err := s.exec(ctx).QueryRow(ctx, `SELECT revision FROM campaigns WHERE id=$1`, campaign.ID).Scan(&actual)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrNotFound
		}
		if err != nil {
			return err
		}
		return &domain.ConflictError{Resource: "campaign", Expected: expectedRevision, Actual: actual}
	}
	return nil
}

func (s *Store) ListCampaigns(ctx context.Context, request application.PageRequest) (application.Page[domain.Campaign], error) {
	request = request.Normalize(
		map[string]struct{}{"updated_at": {}, "created_at": {}, "name": {}, "state": {}},
		map[string]struct{}{"state": {}, "channel": {}, "owner": {}, "query": {}},
	)
	conditions := []string{"TRUE"}
	args := []any{}
	add := func(expression string, value any) {
		args = append(args, value)
		conditions = append(conditions, fmt.Sprintf(expression, len(args)))
	}
	if value := request.Filters["state"]; value != "" {
		add("state=$%d", value)
	}
	if value := request.Filters["owner"]; value != "" {
		add("owner_id=$%d", value)
	}
	if value := request.Filters["query"]; value != "" {
		args = append(args, "%"+value+"%")
		nameArg := len(args)
		args = append(args, "%"+value+"%")
		codeArg := len(args)
		conditions = append(conditions, fmt.Sprintf("(name ILIKE $%d OR code ILIKE $%d)", nameArg, codeArg))
	}
	if value := request.Filters["channel"]; value != "" {
		add("payload->'channels' @> $%d::jsonb", fmt.Sprintf(`[{"channel_code":%q}]`, value))
	}
	where := strings.Join(conditions, " AND ")
	var total int
	if err := s.exec(ctx).QueryRow(ctx, `SELECT count(*) FROM campaigns WHERE `+where, args...).Scan(&total); err != nil {
		return application.Page[domain.Campaign]{}, err
	}
	orderColumn := map[string]string{"updated_at": "updated_at", "created_at": "created_at", "name": "name", "state": "state"}[request.Sort]
	direction := "DESC"
	if request.Direction == "asc" {
		direction = "ASC"
	}
	args = append(args, request.PageSize, (request.Page-1)*request.PageSize)
	query := fmt.Sprintf(`SELECT payload FROM campaigns WHERE %s ORDER BY %s %s, id ASC LIMIT $%d OFFSET $%d`, where, orderColumn, direction, len(args)-1, len(args))
	rows, err := s.exec(ctx).Query(ctx, query, args...)
	if err != nil {
		return application.Page[domain.Campaign]{}, err
	}
	defer rows.Close()
	items := make([]domain.Campaign, 0)
	for rows.Next() {
		var payload []byte
		if err := rows.Scan(&payload); err != nil {
			return application.Page[domain.Campaign]{}, err
		}
		campaign, err := decodeCampaign(payload)
		if err != nil {
			return application.Page[domain.Campaign]{}, err
		}
		items = append(items, campaign)
	}
	if err := rows.Err(); err != nil {
		return application.Page[domain.Campaign]{}, err
	}
	pages := 0
	if total > 0 {
		pages = (total + request.PageSize - 1) / request.PageSize
	}
	return application.Page[domain.Campaign]{Items: items, Page: request.Page, PageSize: request.PageSize, TotalItems: total, TotalPages: pages}, nil
}

func decodeCampaign(payload []byte) (domain.Campaign, error) {
	var campaign domain.Campaign
	if err := json.Unmarshal(payload, &campaign); err != nil {
		return domain.Campaign{}, fmt.Errorf("decode campaign: %w", err)
	}
	return campaign, nil
}
