package domain

import "time"

type MessageStatus string

const (
	MessagePending    MessageStatus = "pending"
	MessageSending    MessageStatus = "sending"
	MessageSent       MessageStatus = "sent"
	MessageFailed     MessageStatus = "failed"
	MessageDeadLetter MessageStatus = "dead_letter"
)

type Message struct {
	ID          int64         `json:"id"`
	CampaignID  int64         `json:"campaign_id"`
	RecipientID int64         `json:"recipient_id"`
	Email       string        `json:"email"`
	Subject     string        `json:"subject"`
	Body        string        `json:"body"`
	Status      MessageStatus `json:"status"`
	Attempts    int           `json:"attempts"`
	LastError   string        `json:"last_error,omitempty"`
	SentAt      *time.Time    `json:"sent_at,omitempty"`
	CreatedAt   time.Time     `json:"created_at"`
}

type OutboxEntry struct {
	ID          int64      `json:"id"`
	AggregateID int64      `json:"aggregate_id"`
	EventType   string     `json:"event_type"`
	Payload     string     `json:"payload"`
	PublishedAt *time.Time `json:"published_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}