package platform

import (
	"sync"
	"time"
)

type UTCSequence struct {
	mu   sync.Mutex
	last time.Time
	read func() time.Time
}

func NewUTCSequence() *UTCSequence {
	return &UTCSequence{read: time.Now}
}

func (s *UTCSequence) Now() time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.read().UTC()
	if !now.After(s.last) {
		now = s.last.Add(time.Nanosecond)
	}
	s.last = now
	return now
}

type FrozenTimeline struct {
	mu      sync.RWMutex
	current time.Time
}

func NewFrozenTimeline(value time.Time) *FrozenTimeline {
	return &FrozenTimeline{current: value.UTC()}
}

func (f *FrozenTimeline) Now() time.Time {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.current
}

func (f *FrozenTimeline) Advance(delta time.Duration) time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.current = f.current.Add(delta)
	return f.current
}

func (f *FrozenTimeline) Set(value time.Time) {
	f.mu.Lock()
	f.current = value.UTC()
	f.mu.Unlock()
}
