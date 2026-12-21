package worker

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/vivasoft-ltd/trackd/internal/domain"
)

type fakeQueue struct {
	mu    sync.Mutex
	pings []domain.Ping
}

func (q *fakeQueue) Dequeue(_ context.Context, n int) ([]domain.Ping, int, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	n = min(n, len(q.pings))
	out := q.pings[:n:n]
	q.pings = q.pings[n:]
	return out, len(q.pings), nil
}

func (q *fakeQueue) Requeue(_ context.Context, pings []domain.Ping) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.pings = append(q.pings, pings...)
	return nil
}

func (q *fakeQueue) len() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.pings)
}

type fakeSaver struct {
	mu       sync.Mutex
	failures int // the first calls that fail
	calls    int
	saved    int
}

func (s *fakeSaver) SavePings(ctx context.Context, pings []domain.Ping) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls++
	if ctx.Err() != nil || s.calls <= s.failures {
		return errors.New("save failed")
	}
	s.saved += len(pings)
	return nil
}

func (s *fakeSaver) savedCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.saved
}

func TestPingWriter_Run(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		queued   int
		failures int
	}{
		{name: "saves the queue in batches", queued: 2*BatchSize + 50},
		{name: "retries failed batches", queued: 10, failures: 2},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			queue := &fakeQueue{pings: make([]domain.Ping, tc.queued)}
			saver := &fakeSaver{failures: tc.failures}
			w := NewPingWriter(queue, saver, 2, 5*time.Millisecond)

			ctx, cancel := context.WithCancel(t.Context())
			done := make(chan struct{})
			go func() {
				defer close(done)
				w.Run(ctx)
			}()

			deadline := time.Now().Add(2 * time.Second)
			for saver.savedCount() < tc.queued && time.Now().Before(deadline) {
				time.Sleep(time.Millisecond)
			}
			cancel()
			<-done

			if saver.savedCount() != tc.queued || queue.len() != 0 {
				t.Errorf("saved %d, %d left in queue; want %d saved, 0 left", saver.savedCount(), queue.len(), tc.queued)
			}
		})
	}
}

func TestPingWriter_saveStopsBackoffOnCancel(t *testing.T) {
	t.Parallel()

	queue, saver := &fakeQueue{}, &fakeSaver{failures: 1}
	w := NewPingWriter(queue, saver, 1, time.Hour) // a backoff that would never end

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	done := make(chan struct{})
	go func() {
		defer close(done)
		w.save(ctx, context.WithoutCancel(ctx), make([]domain.Ping, 1))
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("save kept backing off after cancel")
	}
	if queue.len() != 1 {
		t.Errorf("queue holds %d pings, want the failed batch requeued", queue.len())
	}
}
