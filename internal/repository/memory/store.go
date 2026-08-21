package memory

import (
	"context"
	"sync"

	"github.com/wyw14/cry-074/internal/domain"
)

type memoryState struct {
	campaigns     map[string]domain.Campaign
	campaignCodes map[string]string
	createKeys    map[string]string
	templates     map[string]domain.CampaignTemplate
	assets        map[string]domain.Asset
	exports       map[string]domain.ExportTask
	exportKeys    map[string]string
	snapshots     map[string]domain.VersionSnapshot
	audits        []domain.AuditEvent
	todos         map[string]domain.TodoItem
	reminders     map[string]domain.ReleaseReminder
}

func emptyState() memoryState {
	return memoryState{
		campaigns: map[string]domain.Campaign{}, campaignCodes: map[string]string{}, createKeys: map[string]string{},
		templates: map[string]domain.CampaignTemplate{}, assets: map[string]domain.Asset{},
		exports: map[string]domain.ExportTask{}, exportKeys: map[string]string{},
		snapshots: map[string]domain.VersionSnapshot{}, audits: []domain.AuditEvent{},
		todos: map[string]domain.TodoItem{}, reminders: map[string]domain.ReleaseReminder{},
	}
}

func (state memoryState) fork() memoryState {
	campaigns := make(map[string]domain.Campaign, len(state.campaigns))
	for id, campaign := range state.campaigns {
		campaigns[id] = campaign.Clone()
	}
	return memoryState{
		campaigns:     campaigns,
		campaignCodes: copyIndex(state.campaignCodes),
		createKeys:    copyIndex(state.createKeys),
		templates:     copyIndex(state.templates),
		assets:        copyIndex(state.assets),
		exports:       copyIndex(state.exports),
		exportKeys:    copyIndex(state.exportKeys),
		snapshots:     copyIndex(state.snapshots),
		audits:        append([]domain.AuditEvent(nil), state.audits...),
		todos:         copyIndex(state.todos),
		reminders:     copyIndex(state.reminders),
	}
}

type Store struct {
	gate      sync.RWMutex
	committed memoryState
}

func NewStore() *Store {
	return &Store{committed: emptyState()}
}

type transactionView struct {
	owner *Store
	state *memoryState
}

type transactionKey struct{}

func (s *Store) transaction(ctx context.Context) *transactionView {
	view, _ := ctx.Value(transactionKey{}).(*transactionView)
	if view == nil || view.owner != s {
		return nil
	}
	return view
}

func (s *Store) data(ctx context.Context) *memoryState {
	if view := s.transaction(ctx); view != nil {
		return view.state
	}
	return &s.committed
}

func (s *Store) WithinTransaction(ctx context.Context, fn func(context.Context) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.gate.Lock()
	defer s.gate.Unlock()
	draft := s.committed.fork()
	tx := context.WithValue(ctx, transactionKey{}, &transactionView{owner: s, state: &draft})
	if err := fn(tx); err != nil {
		return err
	}
	s.committed = draft
	return nil
}

func (s *Store) readLock(ctx context.Context) func() {
	if s.transaction(ctx) != nil {
		return func() {}
	}
	s.gate.RLock()
	return s.gate.RUnlock
}

func (s *Store) writeLock(ctx context.Context) func() {
	if s.transaction(ctx) != nil {
		return func() {}
	}
	s.gate.Lock()
	return s.gate.Unlock
}

func copyIndex[K comparable, V any](source map[K]V) map[K]V {
	target := make(map[K]V, len(source))
	for key, value := range source {
		target[key] = value
	}
	return target
}
