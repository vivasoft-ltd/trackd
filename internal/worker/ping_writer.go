package worker

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/vivasoft-ltd/trackd/internal/domain"
)

const BatchSize = 100

type PingQueue interface {
	Dequeue(ctx context.Context, n int) ([]domain.Ping, int, error)
	Requeue(ctx context.Context, pings []domain.Ping) error
}

type PingSaver interface {
	SavePings(ctx context.Context, pings []domain.Ping) error
}

type PingWriter struct {
	queue    PingQueue
	store    PingSaver
	workers  int
	interval time.Duration
}

func NewPingWriter(queue PingQueue, store PingSaver, workers int, interval time.Duration) *PingWriter {
	return &PingWriter{queue: queue, store: store, workers: max(workers, 1), interval: interval}
}

func (w *PingWriter) Run(ctx context.Context) {
	// save and requeue must finish even after ctx is cancelled
	saveCtx := context.WithoutCancel(ctx)
	batches := make(chan []domain.Ping, w.workers*2)

	var wg sync.WaitGroup
	for range w.workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for batch := range batches {
				w.save(ctx, saveCtx, batch)
			}
		}()
	}

	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	slog.Info("ping writer started", "workers", w.workers, "interval", w.interval)
	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
		case <-ticker.C:
			w.drain(ctx, saveCtx, batches)
		}
	}

	close(batches)
	wg.Wait()
	slog.Info("ping writer stopped")
}

func (w *PingWriter) drain(ctx, saveCtx context.Context, batches chan<- []domain.Ping) {
	for {
		pings, remaining, err := w.queue.Dequeue(ctx, BatchSize)
		if err != nil {
			if ctx.Err() == nil {
				slog.Error("cannot dequeue pings", "error", err)
			}
			return
		}
		if len(pings) > 0 {
			select {
			case batches <- pings:
			case <-ctx.Done():
				w.requeue(saveCtx, pings)
				return
			}
		}
		if remaining < BatchSize {
			return
		}
	}
}

func (w *PingWriter) save(ctx, saveCtx context.Context, batch []domain.Ping) {
	err := w.store.SavePings(saveCtx, batch)
	if err == nil {
		slog.Debug("saved pings", "count", len(batch))
		return
	}

	slog.Error("cannot save pings, requeueing", "count", len(batch), "error", err)
	w.requeue(saveCtx, batch)

	select {
	case <-time.After(w.interval):
	case <-ctx.Done():
	}
}

func (w *PingWriter) requeue(ctx context.Context, pings []domain.Ping) {
	if err := w.queue.Requeue(ctx, pings); err != nil {
		slog.Error("cannot requeue pings, they are lost", "count", len(pings), "error", err)
	}
}
