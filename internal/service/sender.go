package service

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/1nsafo/email-sender/internal/domain"
	"golang.org/x/time/rate"
)

type SenderWorker struct {
	messages  MessageRepository
	campaigns CampaignRepository
	mailer    MailSender
	log       *slog.Logger
	limiter   *rate.Limiter
	interval  time.Duration
	batch     int
	workers   int
	maxRetries int
}

type SenderConfig struct {
	Interval   time.Duration
	Batch      int
	Workers    int
	MaxRetries int
	RatePerSec float64
	RateBurst  int
}

func NewSenderWorker(
	messages MessageRepository,
	campaigns CampaignRepository,
	mailer MailSender,
	log *slog.Logger,
	cfg SenderConfig,
) *SenderWorker {
	return &SenderWorker{
		messages:   messages,
		campaigns:  campaigns,
		mailer:     mailer,
		log:        log,
		limiter:    rate.NewLimiter(rate.Limit(cfg.RatePerSec), cfg.RateBurst),
		interval:   cfg.Interval,
		batch:      cfg.Batch,
		workers:    cfg.Workers,
		maxRetries: cfg.MaxRetries,
	}
}

func (s *SenderWorker) Run(ctx context.Context) {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	s.log.Info("sender worker started",
		"interval", s.interval,
		"workers", s.workers,
		"rate", s.limiter.Limit(),
	)

	for {
		select {
		case <-ctx.Done():
			s.log.Info("sender worker stopped")
			return
		case <-ticker.C:
			s.processBatch(ctx)
		}
	}
}

func (s *SenderWorker) processBatch(ctx context.Context) {
	msgs, err := s.messages.FetchPending(ctx, s.batch)
	if err != nil {
		s.log.Error("fetch pending failed", "err", err)
		return
	}
	if len(msgs) == 0 {
		return
	}

	jobs := make(chan *domain.Message, len(msgs))
	var wg sync.WaitGroup

	for i := 0; i < s.workers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for msg := range jobs {
				if ctx.Err() != nil {
					return
				}
				s.sendOne(ctx, workerID, msg)
			}
		}(i)
	}

	for _, msg := range msgs {
		jobs <- msg
	}
	close(jobs)
	wg.Wait()
}

func (s *SenderWorker) sendOne(ctx context.Context, workerID int, msg *domain.Message) {
	if err := s.limiter.Wait(ctx); err != nil {
		return
	}

	if err := s.messages.UpdateStatus(ctx, msg.ID, domain.MessageSending, ""); err != nil {
		s.log.Error("update to sending failed", "msg_id", msg.ID, "err", err)
		return
	}

	if err := s.messages.IncrementAttempts(ctx, msg.ID); err != nil {
		s.log.Error("increment attempts failed", "msg_id", msg.ID, "err", err)
	}

	err := s.mailer.Send(ctx, msg.Email, msg.Subject, msg.Body)
	if err != nil {
		s.log.Error("send failed", "worker", workerID, "msg_id", msg.ID, "email", msg.Email, "err", err)

		status := domain.MessageFailed
		if msg.Attempts+1 >= s.maxRetries {
			status = domain.MessageDeadLetter
		}
		if updateErr := s.messages.UpdateStatus(ctx, msg.ID, status, err.Error()); updateErr != nil {
			s.log.Error("update status failed", "msg_id", msg.ID, "err", updateErr)
		}
		_ = s.campaigns.IncrementFail(ctx, msg.CampaignID)
		return
	}

	now := time.Now().UTC()
	if err := s.messages.MarkSent(ctx, msg.ID, now); err != nil {
		s.log.Error("mark sent failed", "msg_id", msg.ID, "err", err)
		return
	}
	_ = s.campaigns.IncrementSent(ctx, msg.CampaignID)

	s.log.Info("message sent", "worker", workerID, "msg_id", msg.ID, "email", msg.Email)
}