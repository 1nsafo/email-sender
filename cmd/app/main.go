package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/1nsafo/email-sender/internal/config"
	"github.com/1nsafo/email-sender/internal/infrastructure/smtp"
	"github.com/1nsafo/email-sender/internal/repository/postgres"
	"github.com/1nsafo/email-sender/internal/service"
	transporthttp "github.com/1nsafo/email-sender/internal/transport/http"
	"github.com/1nsafo/email-sender/pkg/logger"
)

func main() {
	log := logger.New()
	log.Info("starting email-sender")

	cfg, err := config.Load()
	if err != nil {
		log.Error("config failed", "err", err)
		os.Exit(1)
	}

	startCtx, startCancel := context.WithTimeout(context.Background(), 10*time.Second)
	pool, err := postgres.NewPool(startCtx, cfg.Postgres)
	if err != nil {
		startCancel()
		log.Error("postgres failed", "err", err)
		os.Exit(1)
	}
	defer pool.Close()
	log.Info("postgres connected")
	startCancel()

	campaignRepo := postgres.NewCampaignRepo(pool)
	recipientRepo := postgres.NewRecipientRepo(pool)
	messageRepo := postgres.NewMessageRepo(pool)
	outboxRepo := postgres.NewOutboxRepo(pool)
	txManager := postgres.NewTxManager(pool)

	mailer := smtp.NewClient(smtp.Config{
		Host:    cfg.SMTP.Host,
		Port:    cfg.SMTP.Port,
		From:    cfg.SMTP.From,
		Timeout: cfg.SMTP.Timeout,
	})

	campaignSvc := service.NewCampaignService(
		campaignRepo, recipientRepo, messageRepo, outboxRepo, txManager, log,
	)

	relayWorker := service.NewRelayWorker(outboxRepo, log, cfg.Relay.Interval, cfg.Relay.Batch)

	senderWorker := service.NewSenderWorker(messageRepo, campaignRepo, mailer, log, service.SenderConfig{
		Interval:   cfg.Sender.Interval,
		Batch:      cfg.Sender.Batch,
		Workers:    cfg.Sender.Workers,
		MaxRetries: cfg.Sender.MaxRetries,
		RatePerSec: cfg.Sender.RatePerSec,
		RateBurst:  cfg.Sender.RateBurst,
	})

	handler := transporthttp.NewHandler(campaignSvc, log)
	router := transporthttp.NewRouter(handler, log)

	server := &http.Server{
		Addr:         cfg.HTTPPort,
		Handler:      router,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	rootCtx, rootCancel := context.WithCancel(context.Background())
	defer rootCancel()

	var wg sync.WaitGroup

	wg.Add(1)
	go func() { defer wg.Done(); relayWorker.Run(rootCtx) }()

	wg.Add(1)
	go func() { defer wg.Done(); senderWorker.Run(rootCtx) }()

	wg.Add(1)
	go func() {
		defer wg.Done()
		log.Info("http server listening", "addr", cfg.HTTPPort)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("http error", "err", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit
	log.Info("shutdown", "signal", sig.String())

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer shutdownCancel()

	_ = server.Shutdown(shutdownCtx)
	rootCancel()
	wg.Wait()
	log.Info("stopped")
}