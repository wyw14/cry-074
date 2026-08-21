package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"sort"

	"github.com/jackc/pgx/v5"
	"github.com/wyw14/cry-074/internal/domain"
)

func (s *Store) SaveTemplate(ctx context.Context, template domain.CampaignTemplate) error {
	payload, err := json.Marshal(template)
	if err != nil {
		return err
	}
	_, err = s.exec(ctx).Exec(ctx, `
		INSERT INTO campaign_templates (id,name,version,archived,payload,created_at) VALUES ($1,$2,$3,$4,$5,$6)
		ON CONFLICT (id) DO UPDATE SET name=EXCLUDED.name,version=EXCLUDED.version,archived=EXCLUDED.archived,payload=EXCLUDED.payload
		WHERE campaign_templates.version < EXCLUDED.version`, template.ID, template.Name, template.Version, template.Archived, payload, template.CreatedAt)
	return err
}

func (s *Store) GetTemplate(ctx context.Context, id string) (domain.CampaignTemplate, error) {
	var payload []byte
	err := s.exec(ctx).QueryRow(ctx, `SELECT payload FROM campaign_templates WHERE id=$1`, id).Scan(&payload)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.CampaignTemplate{}, domain.ErrNotFound
	}
	var template domain.CampaignTemplate
	if err != nil {
		return template, err
	}
	return template, json.Unmarshal(payload, &template)
}

func (s *Store) ListTemplates(ctx context.Context) ([]domain.CampaignTemplate, error) {
	rows, err := s.exec(ctx).Query(ctx, `SELECT payload FROM campaign_templates ORDER BY name,version DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []domain.CampaignTemplate{}
	for rows.Next() {
		var payload []byte
		var item domain.CampaignTemplate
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

func (s *Store) SaveAsset(ctx context.Context, asset domain.Asset, expectedRevision int64) error {
	asset.Revision = expectedRevision + 1
	payload, err := json.Marshal(asset)
	if err != nil {
		return err
	}
	if expectedRevision == 0 {
		_, err = s.exec(ctx).Exec(ctx, `INSERT INTO assets (id,name,status,media_type,authorized_to,revision,payload,updated_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
			asset.ID, asset.Name, asset.Status, asset.MediaType, asset.AuthorizedTo, asset.Revision, payload, asset.UpdatedAt)
		if uniqueViolation(err) {
			return domain.ErrConflict
		}
		return err
	}
	tag, err := s.exec(ctx).Exec(ctx, `UPDATE assets SET name=$2,status=$3,media_type=$4,authorized_to=$5,revision=$6,payload=$7,updated_at=$8 WHERE id=$1 AND revision=$9`,
		asset.ID, asset.Name, asset.Status, asset.MediaType, asset.AuthorizedTo, asset.Revision, payload, asset.UpdatedAt, expectedRevision)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrRevisionConflict
	}
	return nil
}

func (s *Store) GetAsset(ctx context.Context, id string) (domain.Asset, error) {
	var payload []byte
	err := s.exec(ctx).QueryRow(ctx, `SELECT payload FROM assets WHERE id=$1`, id).Scan(&payload)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Asset{}, domain.ErrNotFound
	}
	var asset domain.Asset
	if err != nil {
		return asset, err
	}
	return asset, json.Unmarshal(payload, &asset)
}

func (s *Store) ListAssets(ctx context.Context) ([]domain.Asset, error) {
	rows, err := s.exec(ctx).Query(ctx, `SELECT payload FROM assets ORDER BY name,id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []domain.Asset{}
	for rows.Next() {
		var payload []byte
		var item domain.Asset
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

func (s *Store) FindAssetUsage(ctx context.Context, assetID string) ([]domain.AssetImpact, error) {
	rows, err := s.exec(ctx).Query(ctx, `SELECT payload FROM campaigns WHERE payload::text LIKE $1`, "%"+assetID+"%")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	impact := domain.AssetImpact{AssetID: assetID}
	for rows.Next() {
		var payload []byte
		if err := rows.Scan(&payload); err != nil {
			return nil, err
		}
		campaign, err := decodeCampaign(payload)
		if err != nil {
			return nil, err
		}
		found := false
		for key, draft := range campaign.Variants {
			for _, boundID := range draft.AssetBindings {
				if boundID == assetID {
					impact.DraftKeys = append(impact.DraftKeys, key)
					found = true
					break
				}
			}
		}
		if found {
			impact.CampaignIDs = append(impact.CampaignIDs, campaign.ID)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	sort.Strings(impact.CampaignIDs)
	sort.Strings(impact.DraftKeys)
	if len(impact.CampaignIDs) == 0 {
		if _, err := s.GetAsset(ctx, assetID); err != nil {
			return nil, err
		}
		return []domain.AssetImpact{}, nil
	}
	return []domain.AssetImpact{impact}, nil
}
