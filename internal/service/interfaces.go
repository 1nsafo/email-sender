package service

import (
	"context"
	"time"

	"github.com/1nsafo/email-sender/internal/domain"
)

type CampaignRepository interface {
	Create(ctx context.Context, c *domain.Campaign) (*domain.Campaign, error)
	GetByID(ctx context.Context, id int64) (*domain.Campaign, error)
	List(ctx context.Context) ([]*domain.Campaign, error)
	UpdateStatus(ctx context.Context, id int64, status domain.CampaignStatus) error
	IncrementSent(ctx context.Context, id int64) error
	IncrementFail(ctx context.Context, id int64) error
}

type RecipientRepository interface {
	AddBatch(ctx context.Context, recipients []*domain.Recipient) error
	ListByCampaign(ctx context.Context, campaignID int64) ([]*domain.Recipient, error)
	CountByCampaign(ctx context.Context, campaignID int64) (int, error)
}

type MessageRepository interface {
	CreateBatch(ctx context.Context, messages []*domain.Message) error
	FetchPending(ctx context.Context, limit int) ([]*domain.Message, error)
	UpdateStatus(ctx context.Context, id int64, status domain.MessageStatus, errMsg string) error
	MarkSent(ctx context.Context, id int64, sentAt time.Time) error
	IncrementAttempts(ctx context.Context, id int64) error
	CountByStatus(ctx context.Context, campaignID int64) (map[domain.MessageStatus]int, error)
}

type OutboxRepository interface {
	InsertInTx(ctx context.Context, tx interface{}, entry *domain.OutboxEntry) error
	FetchUnpublished(ctx context.Context, limit int) ([]*domain.OutboxEntry, error)
	MarkPublished(ctx context.Context, id int64) error
}

type TxManager interface {
	WithTx(ctx context.Context, fn func(ctx context.Context, tx interface{}) error) error
}

type MailSender interface {
	Send(ctx context.Context, to, subject, body string) error
}