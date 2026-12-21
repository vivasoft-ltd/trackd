package service

import (
	"context"
	"log/slog"
	"sync"

	"github.com/vivasoft-ltd/trackd/internal/domain"

	"github.com/google/uuid"
)

// a slow subscriber starts losing pings after this many
const trackerBuffer = 16

type Tracker struct {
	mu      sync.RWMutex
	subs    map[uuid.UUID]map[chan domain.Ping]struct{}
	stopped bool
}

func NewTracker() *Tracker {
	return &Tracker{subs: make(map[uuid.UUID]map[chan domain.Ping]struct{})}
}

// closes every subscriber channel when it returns
func (t *Tracker) Run(ctx context.Context, in <-chan domain.Ping) {
	defer t.closeAll()
	for {
		select {
		case <-ctx.Done():
			return
		case p, ok := <-in:
			if !ok {
				return
			}
			t.dispatch(p)
		}
	}
}

func (t *Tracker) Subscribe(memberID uuid.UUID) (<-chan domain.Ping, func()) {
	ch := make(chan domain.Ping, trackerBuffer)

	t.mu.Lock()
	if t.stopped {
		t.mu.Unlock()
		close(ch)
		return ch, func() {}
	}
	if t.subs[memberID] == nil {
		t.subs[memberID] = make(map[chan domain.Ping]struct{})
	}
	t.subs[memberID][ch] = struct{}{}
	t.mu.Unlock()

	return ch, func() { t.unsubscribe(memberID, ch) }
}

func (t *Tracker) unsubscribe(memberID uuid.UUID, ch chan domain.Ping) {
	t.mu.Lock()
	defer t.mu.Unlock()

	subs := t.subs[memberID]
	if _, ok := subs[ch]; !ok {
		return
	}
	delete(subs, ch)
	close(ch)
	if len(subs) == 0 {
		delete(t.subs, memberID)
	}
}

func (t *Tracker) dispatch(p domain.Ping) {
	t.mu.RLock()
	defer t.mu.RUnlock()

	for ch := range t.subs[p.MemberID] {
		select {
		case ch <- p:
		default:
			slog.Debug("tracker subscriber is full, dropping ping", "member_id", p.MemberID)
		}
	}
}

func (t *Tracker) closeAll() {
	t.mu.Lock()
	defer t.mu.Unlock()

	for _, subs := range t.subs {
		for ch := range subs {
			close(ch)
		}
	}
	clear(t.subs)
	t.stopped = true
}
