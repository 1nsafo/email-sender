package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/1nsafo/email-sender/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MessageRepo struct {
	pool *pgxpool.Pool
}

func NewMessageRepo(pool *pgxpool.Pool) *MessageRepo {
	return &MessageRepo{pool: pool}
}

func (r *MessageRepo) CreateBatch(ctx context.Context, messages []*domain.Message) error {
	const query = `
		INSERT INTO messages (campaign_id, recipient_id, email, subject, body, status)
		VALUES ($1, $2, $3, $4, $5, $6)`

	batch := &pgxpool.Pool{}
	_ = batch

	for _, m := range messages {
		_, err := r.pool.Exec(ctx, query,
			m.CampaignID, m.RecipientID, m.Email, m.Subject, m.Body, m.Status)
		if err != nil {
			return fmt.Errorf("insert message: %w", err)
		}
	}
	return nil
}

func (r *MessageRepo) FetchPending(ctx context.Context, limit int) ([]*domain.Message, error) {
	const query = `
		SELECT id, campaign_id, recipient_id, email, subject, body, status, attempts, created_at
		FROM messages
		WHERE status IN ('pending', 'failed')
		ORDER BY created_at
		LIMIT $1
		FOR UPDATE SKIP LOCKED`

	rows, err := r.pool.Query(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("fetch pending: %w", err)
	}
	defer rows.Close()

	var result []*domain.Message
	for rows.Next() {
		var m domain.Message
		if err := rows.Scan(
			&m.ID, &m.CampaignID, &m.RecipientID, &m.Email,
			&m.Subject, &m.Body, &m.Status, &m.Attempts, &m.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan: %w", err)
		}
		result = append(result, &m)
	}
	return result, nil
}

func (r *MessageRepo) UpdateStatus(ctx context.Context, id int64, status domain.MessageStatus, errMsg string) error {
	const query = `UPDATE messages SET status = $1, last_error = $2 WHERE id = $3`
	_, err := r.pool.Exec(ctx, query, status, errMsg, id)
	return err
}

func (r *MessageRepo) MarkSent(ctx context.Context, id int64, sentAt time.Time) error {
	const query = `UPDATE messages SET status = 'sent', sent_at = $1 WHERE id = $2`
	_, err := r.pool.Exec(ctx, query, sentAt, id)
	return err
}

func (r *MessageRepo) IncrementAttempts(ctx context.Context, id int64) error {
	const query = `UPDATE messages SET attempts = attempts + 1 WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, id)
	return err
}

func (r *MessageRepo) CountByStatus(ctx context.Context, campaignID int64) (map[domain.MessageStatus]int, error) {
	const query = `
		SELECT status, count(*)
		FROM messages
		WHERE campaign_id = $1
		GROUP BY status`

	rows, err := r.pool.Query(ctx, query, campaignID)
	if err != nil {
		return nil, fmt.Errorf("count by status: %w", err)
	}
	defer rows.Close()

	result := make(map[domain.MessageStatus]int)
	for rows.Next() {
		var status domain.MessageStatus
		var count int
		if err := rows.Scan(&status, &count); err != nil {
			return nil, err
		}
		result[status] = count
	}
	return result, nil
}