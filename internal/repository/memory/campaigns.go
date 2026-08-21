package memory

import (
	"context"
	"sort"
	"strings"

	"github.com/wyw14/cry-074/internal/application"
	"github.com/wyw14/cry-074/internal/domain"
)

func (s *Store) CreateCampaign(ctx context.Context, campaign domain.Campaign, idempotencyKey string) error {
	unlock := s.writeLock(ctx)
	defer unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if existingID, exists := s.data(ctx).createKeys[idempotencyKey]; exists {
		if existingID == campaign.ID {
			return nil
		}
		return domain.ErrIdempotency
	}
	code := domain.NormalizeCode(campaign.Code)
	if _, exists := s.data(ctx).campaignCodes[code]; exists {
		return domain.ErrConflict
	}
	if _, exists := s.data(ctx).campaigns[campaign.ID]; exists {
		return domain.ErrConflict
	}
	s.data(ctx).campaigns[campaign.ID] = campaign.Clone()
	s.data(ctx).campaignCodes[code] = campaign.ID
	s.data(ctx).createKeys[idempotencyKey] = campaign.ID
	return nil
}

func (s *Store) GetCampaign(ctx context.Context, id string) (domain.Campaign, error) {
	unlock := s.readLock(ctx)
	defer unlock()
	if err := ctx.Err(); err != nil {
		return domain.Campaign{}, err
	}
	campaign, exists := s.data(ctx).campaigns[id]
	if !exists {
		return domain.Campaign{}, domain.ErrNotFound
	}
	return campaign.Clone(), nil
}

func (s *Store) GetCampaignByCode(ctx context.Context, code string) (domain.Campaign, error) {
	unlock := s.readLock(ctx)
	defer unlock()
	id, exists := s.data(ctx).campaignCodes[domain.NormalizeCode(code)]
	if !exists {
		return domain.Campaign{}, domain.ErrNotFound
	}
	return s.data(ctx).campaigns[id].Clone(), nil
}

func (s *Store) UpdateCampaign(ctx context.Context, campaign domain.Campaign, expectedRevision int64) error {
	unlock := s.writeLock(ctx)
	defer unlock()
	current, exists := s.data(ctx).campaigns[campaign.ID]
	if !exists {
		return domain.ErrNotFound
	}
	if current.Revision != expectedRevision {
		return &domain.ConflictError{Resource: "campaign", Expected: expectedRevision, Actual: current.Revision}
	}
	oldCode := domain.NormalizeCode(current.Code)
	newCode := domain.NormalizeCode(campaign.Code)
	if oldCode != newCode {
		if id, exists := s.data(ctx).campaignCodes[newCode]; exists && id != campaign.ID {
			return domain.ErrConflict
		}
		delete(s.data(ctx).campaignCodes, oldCode)
		s.data(ctx).campaignCodes[newCode] = campaign.ID
	}
	campaign.Revision = expectedRevision + 1
	s.data(ctx).campaigns[campaign.ID] = campaign.Clone()
	return nil
}

func (s *Store) ListCampaigns(ctx context.Context, request application.PageRequest) (application.Page[domain.Campaign], error) {
	unlock := s.readLock(ctx)
	defer unlock()
	request = request.Normalize(
		map[string]struct{}{"updated_at": {}, "created_at": {}, "name": {}, "state": {}},
		map[string]struct{}{"state": {}, "channel": {}, "owner": {}, "query": {}},
	)
	items := make([]domain.Campaign, 0, len(s.data(ctx).campaigns))
	for _, campaign := range s.data(ctx).campaigns {
		if !campaignMatches(campaign, request.Filters) {
			continue
		}
		items = append(items, campaign.Clone())
	}
	sort.SliceStable(items, func(i, j int) bool {
		less := false
		switch request.Sort {
		case "created_at":
			less = items[i].CreatedAt.Before(items[j].CreatedAt)
		case "name":
			less = strings.ToLower(items[i].Name) < strings.ToLower(items[j].Name)
		case "state":
			less = items[i].State < items[j].State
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

func campaignMatches(campaign domain.Campaign, filters map[string]string) bool {
	if value := filters["state"]; value != "" && string(campaign.State) != value {
		return false
	}
	if value := filters["owner"]; value != "" && campaign.UpdatedBy != value && campaign.CreatedBy != value {
		return false
	}
	if value := filters["channel"]; value != "" {
		if _, ok := campaign.Channel(value); !ok {
			return false
		}
	}
	if value := strings.ToLower(filters["query"]); value != "" {
		if !strings.Contains(strings.ToLower(campaign.Name), value) && !strings.Contains(strings.ToLower(campaign.Code), value) {
			return false
		}
	}
	return true
}

func paginate[T any](items []T, request application.PageRequest) application.Page[T] {
	total := len(items)
	start := (request.Page - 1) * request.PageSize
	if start > total {
		start = total
	}
	end := start + request.PageSize
	if end > total {
		end = total
	}
	totalPages := 0
	if total > 0 {
		totalPages = (total + request.PageSize - 1) / request.PageSize
	}
	return application.Page[T]{Items: items[start:end], Page: request.Page, PageSize: request.PageSize, TotalItems: total, TotalPages: totalPages}
}
