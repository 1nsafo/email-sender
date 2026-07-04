package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/1nsafo/email-sender/internal/domain"
)

type CampaignService struct {
	campaigns  CampaignRepository
	recipients RecipientRepository
	messages   MessageRepository
	outbox     OutboxRepository
	txm        TxManager
	log        *slog.Logger
}

func NewCampaignService(
	campaigns CampaignRepository,
	recipients RecipientRepository,
	messages MessageRepository,
	outbox OutboxRepository,
	txm TxManager,
	log *slog.Logger,
) *CampaignService {
	return &CampaignService{
		campaigns:  campaigns,
		recipients: recipients,
		messages:   messages,
		outbox:     outbox,
		txm:        txm,
		log:        log,
	}
}

func (s *CampaignService) Create(ctx context.Context, name, subject, body string) (*domain.Campaign, error) {
	c := &domain.Campaign{
		Name:    name,
		Subject: subject,
		Body:    body,
		Status:  domain.CampaignDraft,
	}
	created, err := s.campaigns.Create(ctx, c)
	if err != nil {
		return nil, fmt.Errorf("create campaign: %w", err)
	}
	s.log.Info("campaign created", "id", created.ID, "name", name)
	return created, nil
}

func (s *CampaignService) AddRecipients(ctx context.Context, campaignID int64, recipients []*domain.Recipient) error {
	c, err := s.campaigns.GetByID(ctx, campaignID)
	if err != nil {
		return err
	}
	if c.Status != domain.CampaignDraft {
		return domain.ErrCampaignNotDraft
	}

	for _, r := range recipients {
		r.CampaignID = campaignID
	}
	if err := s.recipients.AddBatch(ctx, recipients); err != nil {
		return fmt.Errorf("add recipients: %w", err)
	}
	s.log.Info("recipients added", "campaign_id", campaignID, "count", len(recipients))
	return nil
}

func (s *CampaignService) Start(ctx context.Context, campaignID int64) error {
	return s.txm.WithTx(ctx, func(ctx context.Context, tx interface{}) error {
		c, err := s.campaigns.GetByID(ctx, campaignID)
		if err != nil {
			return err
		}
		if c.Status != domain.CampaignDraft {
			return domain.ErrCampaignNotDraft
		}

		recs, err := s.recipients.ListByCampaign(ctx, campaignID)
		if err != nil {
			return fmt.Errorf("list recipients: %w", err)
		}
		if len(recs) == 0 {
			return domain.ErrNoRecipients
		}

		msgs := make([]*domain.Message, len(recs))
		for i, r := range recs {
			msgs[i] = &domain.Message{
				CampaignID:  campaignID,
				RecipientID: r.ID,
				Email:       r.Email,
				Subject:     c.Subject,
				Body:        c.Body,
				Status:      domain.MessagePending,
			}
		}
		if err := s.messages.CreateBatch(ctx, msgs); err != nil {
			return fmt.Errorf("create messages: %w", err)
		}

		payload, _ := json.Marshal(map[string]interface{}{
			"campaign_id": campaignID,
			"count":       len(msgs),
		})
		outboxEntry := &domain.OutboxEntry{
			AggregateID: campaignID,
			EventType:   "campaign.started",
			Payload:     string(payload),
		}
		if err := s.outbox.InsertInTx(ctx, tx, outboxEntry); err != nil {
			return fmt.Errorf("insert outbox: %w", err)
		}

		if err := s.campaigns.UpdateStatus(ctx, campaignID, domain.CampaignStarted); err != nil {
			return fmt.Errorf("update status: %w", err)
		}

		s.log.Info("campaign started", "id", campaignID, "messages", len(msgs))
		return nil
	})
}

func (s *CampaignService) GetByID(ctx context.Context, id int64) (*domain.Campaign, error) {
	return s.campaigns.GetByID(ctx, id)
}

func (s *CampaignService) List(ctx context.Context) ([]*domain.Campaign, error) {
	return s.campaigns.List(ctx)
}

func (s *CampaignService) Stats(ctx context.Context, campaignID int64) (map[domain.MessageStatus]int, error) {
	return s.messages.CountByStatus(ctx, campaignID)
}