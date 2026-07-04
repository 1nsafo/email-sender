package postgres

import (
	"context"
	"fmt"

	"github.com/1nsafo/email-sender/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RecipientRepo struct {
	pool *pgxpool.Pool
}

func NewRecipientRepo(pool *pgxpool.Pool) *RecipientRepo {
	return &RecipientRepo{pool: pool}
}

func (r *RecipientRepo) AddBatch(ctx context.Context, recipients []*domain.Recipient) error {
	const query = `
		INSERT INTO recipients (campaign_id, email, name)
		VALUES ($1, $2, $3)
		RETURNING id`

	for _, rec := range recipients {
		err := r.pool.QueryRow(ctx, query, rec.CampaignID, rec.Email, rec.Name).Scan(&rec.ID)
		if err != nil {
			return fmt.Errorf("insert recipient: %w", err)
		}
	}
	return nil
}

func (r *RecipientRepo) ListByCampaign(ctx context.Context, campaignID int64) ([]*domain.Recipient, error) {
	const query = `
		SELECT id, campaign_id, email, name
		FROM recipients WHERE campaign_id = $1`

	rows, err := r.pool.Query(ctx, query, campaignID)
	if err != nil {
		return nil, fmt.Errorf("list recipients: %w", err)
	}
	defer rows.Close()

	var result []*domain.Recipient
	for rows.Next() {
		var rec domain.Recipient
		if err := rows.Scan(&rec.ID, &rec.CampaignID, &rec.Email, &rec.Name); err != nil {
			return nil, err
		}
		result = append(result, &rec)
	}
	return result, nil
}

func (r *RecipientRepo) CountByCampaign(ctx context.Context, campaignID int64) (int, error) {
	var count int
	err := r.pool.QueryRow(ctx, `SELECT count(*) FROM recipients WHERE campaign_id = $1`, campaignID).Scan(&count)
	return count, err
}