package memory

import (
	"context"
	"sort"

	"github.com/wyw14/cry-074/internal/domain"
)

func (s *Store) SaveTemplate(ctx context.Context, template domain.CampaignTemplate) error {
	unlock := s.writeLock(ctx)
	defer unlock()
	if err := template.Validate(); err != nil {
		return err
	}
	current, exists := s.data(ctx).templates[template.ID]
	if exists && template.Version <= current.Version {
		return domain.ErrConflict
	}
	s.data(ctx).templates[template.ID] = template
	return nil
}

func (s *Store) GetTemplate(ctx context.Context, id string) (domain.CampaignTemplate, error) {
	unlock := s.readLock(ctx)
	defer unlock()
	template, exists := s.data(ctx).templates[id]
	if !exists {
		return domain.CampaignTemplate{}, domain.ErrNotFound
	}
	return template, nil
}

func (s *Store) ListTemplates(ctx context.Context) ([]domain.CampaignTemplate, error) {
	unlock := s.readLock(ctx)
	defer unlock()
	items := make([]domain.CampaignTemplate, 0, len(s.data(ctx).templates))
	for _, template := range s.data(ctx).templates {
		items = append(items, template)
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Name == items[j].Name {
			return items[i].Version > items[j].Version
		}
		return items[i].Name < items[j].Name
	})
	return items, nil
}
