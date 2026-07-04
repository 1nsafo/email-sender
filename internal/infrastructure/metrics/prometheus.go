package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	HTTPRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total HTTP requests",
		},
		[]string{"method", "path", "status"},
	)

	HTTPRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "path"},
	)

	MessagesSentTotal = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "messages_sent_total",
			Help: "Total messages sent successfully",
		},
	)

	MessagesFailedTotal = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "messages_failed_total",
			Help: "Total messages failed",
		},
	)

	MessagesDeadLetterTotal = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "messages_dead_letter_total",
			Help: "Total messages moved to dead letter",
		},
	)

	MessageSendDuration = promauto.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "message_send_duration_seconds",
			Help:    "Time to send one message via SMTP",
			Buckets: []float64{0.01, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5},
		},
	)

	OutboxPendingGauge = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "outbox_pending_entries",
			Help: "Number of unpublished outbox entries",
		},
	)
)