package http

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/1nsafo/email-sender/internal/domain"
	"github.com/go-chi/chi/v5"
)

type CampaignService interface {
	Create(ctx context.Context, name, subject, body string) (*domain.Campaign, error)
	AddRecipients(ctx context.Context, campaignID int64, recipients []*domain.Recipient) error
	Start(ctx context.Context, campaignID int64) error
	GetByID(ctx context.Context, id int64) (*domain.Campaign, error)
	List(ctx context.Context) ([]*domain.Campaign, error)
	Stats(ctx context.Context, campaignID int64) (map[domain.MessageStatus]int, error)
}

type Handler struct {
	svc CampaignService
	log *slog.Logger
}

func NewHandler(svc CampaignService, log *slog.Logger) *Handler {
	return &Handler{svc: svc, log: log}
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) CreateCampaign(w http.ResponseWriter, r *http.Request) {
	var req CreateCampaignRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	c, err := h.svc.Create(r.Context(), req.Name, req.Subject, req.Body)
	if err != nil {
		h.log.Error("create campaign failed", "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusCreated, toCampaignResponse(c))
}

func (h *Handler) AddRecipients(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	var req AddRecipientsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	recs := make([]*domain.Recipient, len(req.Recipients))
	for i, r := range req.Recipients {
		recs[i] = &domain.Recipient{Email: r.Email, Name: r.Name}
	}
	if err := h.svc.AddRecipients(r.Context(), id, recs); err != nil {
		switch {
		case errors.Is(err, domain.ErrCampaignNotFound):
			writeError(w, http.StatusNotFound, err.Error())
		case errors.Is(err, domain.ErrCampaignNotDraft):
			writeError(w, http.StatusConflict, err.Error())
		default:
			h.log.Error("add recipients failed", "err", err)
			writeError(w, http.StatusInternalServerError, "internal error")
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "added"})
}

func (h *Handler) StartCampaign(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.svc.Start(r.Context(), id); err != nil {
		switch {
		case errors.Is(err, domain.ErrCampaignNotFound):
			writeError(w, http.StatusNotFound, err.Error())
		case errors.Is(err, domain.ErrCampaignNotDraft):
			writeError(w, http.StatusConflict, err.Error())
		case errors.Is(err, domain.ErrNoRecipients):
			writeError(w, http.StatusBadRequest, err.Error())
		default:
			h.log.Error("start campaign failed", "err", err)
			writeError(w, http.StatusInternalServerError, "internal error")
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "started"})
}

func (h *Handler) GetCampaign(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	c, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrCampaignNotFound) {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, toCampaignResponse(c))
}

func (h *Handler) ListCampaigns(w http.ResponseWriter, r *http.Request) {
	list, err := h.svc.List(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	resp := make([]CampaignResponse, len(list))
	for i, c := range list {
		resp[i] = toCampaignResponse(c)
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *Handler) GetStats(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	stats, err := h.svc.Stats(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, StatsResponse{
		Pending:    stats[domain.MessagePending],
		Sending:    stats[domain.MessageSending],
		Sent:       stats[domain.MessageSent],
		Failed:     stats[domain.MessageFailed],
		DeadLetter: stats[domain.MessageDeadLetter],
	})
}

func toCampaignResponse(c *domain.Campaign) CampaignResponse {
	return CampaignResponse{
		ID: c.ID, Name: c.Name, Subject: c.Subject,
		Status: string(c.Status), TotalCount: c.TotalCount,
		SentCount: c.SentCount, FailCount: c.FailCount,
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, ErrorResponse{Error: msg})
}