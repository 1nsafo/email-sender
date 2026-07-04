package http

import (
	"log/slog"
	"net/http"

	"github.com/1nsafo/email-sender/internal/transport/http/middleware"
	"github.com/go-chi/chi/v5"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func NewRouter(h *Handler, log *slog.Logger) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.Recover(log))
	r.Use(middleware.Logging(log))
	r.Use(middleware.Metrics)

	r.Get("/health", h.Health)
	r.Handle("/metrics", promhttp.Handler())

	r.Route("/campaigns", func(r chi.Router) {
		r.Post("/", h.CreateCampaign)
		r.Get("/", h.ListCampaigns)
		r.Get("/{id}", h.GetCampaign)
		r.Post("/{id}/recipients", h.AddRecipients)
		r.Post("/{id}/start", h.StartCampaign)
		r.Get("/{id}/stats", h.GetStats)
	})

	return r
}