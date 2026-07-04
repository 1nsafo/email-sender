package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/1nsafo/email-sender/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CampaignRepo struct {
	pool *pgxpool.Pool
}

func NewCampaignRepo(pool *pgxpool.Pool) *CampaignRepo {
	return &CampaignRepo{pool: pool}
}

func (r *CampaignRepo) Create(ctx context.Context, c *domain.Campaign) (*domain.Campaign, error) {
	const query = `
		INSERT INTO campaigns (name, subject, body, status)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at`

	err := r.pool.QueryRow(ctx, query, c.Name, c.Subject, c.Body, c.Status).
		Scan(&c.ID, &c.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("insert campaign: %w", err)
	}
	return c, nil
}

func (r *CampaignRepo) GetByID(ctx context.Context, id int64) (*domain.Campaign, error) {
	const query = `
		SELECT id, name, subject, body, status, total_count, sent_count, fail_count, created_at
		FROM campaigns WHERE id = $1`

	var c domain.Campaign
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&c.ID, &c.Name, &c.Subject, &c.Body, &c.Status,
		&c.TotalCount, &c.SentCount, &c.FailCount, &c.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrCampaignNotFound
		}
		return nil, fmt.Errorf("get campaign: %w", err)
	}
	return &c, nil
}

func (r *CampaignRepo) List(ctx context.Context) ([]*domain.Campaign, error) {
	const query = `
		SELECT id, name, subject, body, status, total_count, sent_count, fail_count, created_at
		FROM campaigns ORDER BY created_at DESC`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list campaigns: %w", err)
	}
	defer rows.Close()

	var result []*domain.Campaign
	for rows.Next() {
		var c domain.Campaign
		if err := rows.Scan(
			&c.ID, &c.Name, &c.Subject, &c.Body, &c.Status,
			&c.TotalCount, &c.SentCount, &c.FailCount, &c.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan: %w", err)
		}
		result = append(result, &c)
	}
	return result, nil
}

func (r *CampaignRepo) UpdateStatus(ctx context.Context, id int64, status domain.CampaignStatus) error {
	const query = `UPDATE campaigns SET status = $1 WHERE id = $2`
	_, err := r.pool.Exec(ctx, query, status, id)
	return err
}

func (r *CampaignRepo) IncrementSent(ctx context.Context, id int64) error {
	const query = `UPDATE campaigns SET sent_count = sent_count + 1 WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, id)
	return err
}

func (r *CampaignRepo) IncrementFail(ctx context.Context, id int64) error {
	const query = `UPDATE campaigns SET fail_count = fail_count + 1 WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, id)
	return err
}