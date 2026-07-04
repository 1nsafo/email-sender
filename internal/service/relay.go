package service

import (
	"context"
	"log/slog"
	"time"
)

type RelayWorker struct {
	outbox   OutboxRepository
	log      *slog.Logger
	interval time.Duration
	batch    int
}

func NewRelayWorker(outbox OutboxRepository, log *slog.Logger, interval time.Duration, batch int) *RelayWorker {
	return &RelayWorker{outbox: outbox, log: log, interval: interval, batch: batch}
}

func (r *RelayWorker) Run(ctx context.Context) {
	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()

	r.log.Info("relay worker started", "interval", r.interval)

	for {
		select {
		case <-ctx.Done():
			r.log.Info("relay worker stopped")
			return
		case <-ticker.C:
			r.process(ctx)
		}
	}
}

func (r *RelayWorker) process(ctx context.Context) {
	entries, err := r.outbox.FetchUnpublished(ctx, r.batch)
	if err != nil {
		r.log.Error("fetch outbox failed", "err", err)
		return
	}

	for _, entry := range entries {
		if err := r.outbox.MarkPublished(ctx, entry.ID); err != nil {
			r.log.Error("mark published failed", "id", entry.ID, "err", err)
			continue
		}
		r.log.Info("outbox entry published",
			"id", entry.ID,
			"event_type", entry.EventType,
			"aggregate_id", entry.AggregateID,
		)
	}
}