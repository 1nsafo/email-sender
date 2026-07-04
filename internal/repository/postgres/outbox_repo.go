package postgres

import (
	"context"
	"fmt"

	"github.com/1nsafo/email-sender/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type OutboxRepo struct {
	pool *pgxpool.Pool
}

func NewOutboxRepo(pool *pgxpool.Pool) *OutboxRepo {
	return &OutboxRepo{pool: pool}
}

func (r *OutboxRepo) InsertInTx(ctx context.Context, tx interface{}, entry *domain.OutboxEntry) error {
	pgxTx, ok := tx.(pgx.Tx)
	if !ok {
		return fmt.Errorf("invalid tx type")
	}

	const query = `
		INSERT INTO outbox (aggregate_id, event_type, payload)
		VALUES ($1, $2, $3)
		RETURNING id, created_at`

	return pgxTx.QueryRow(ctx, query, entry.AggregateID, entry.EventType, entry.Payload).
		Scan(&entry.ID, &entry.CreatedAt)
}

func (r *OutboxRepo) FetchUnpublished(ctx context.Context, limit int) ([]*domain.OutboxEntry, error) {
	const query = `
		SELECT id, aggregate_id, event_type, payload, created_at
		FROM outbox
		WHERE published_at IS NULL
		ORDER BY created_at
		LIMIT $1`

	rows, err := r.pool.Query(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("fetch outbox: %w", err)
	}
	defer rows.Close()

	var result []*domain.OutboxEntry
	for rows.Next() {
		var e domain.OutboxEntry
		if err := rows.Scan(&e.ID, &e.AggregateID, &e.EventType, &e.Payload, &e.CreatedAt); err != nil {
			return nil, err
		}
		result = append(result, &e)
	}
	return result, nil
}

func (r *OutboxRepo) MarkPublished(ctx context.Context, id int64) error {
	const query = `UPDATE outbox SET published_at = now() WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, id)
	return err
}