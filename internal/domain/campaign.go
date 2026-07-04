package domain

import "time"

type CampaignStatus string

const (
	CampaignDraft     CampaignStatus = "draft"
	CampaignStarted   CampaignStatus = "started"
	CampaignCompleted CampaignStatus = "completed"
)

type Campaign struct {
	ID         int64          `json:"id"`
	Name       string         `json:"name"`
	Subject    string         `json:"subject"`
	Body       string         `json:"body"`
	Status     CampaignStatus `json:"status"`
	TotalCount int            `json:"total_count"`
	SentCount  int            `json:"sent_count"`
	FailCount  int            `json:"fail_count"`
	CreatedAt  time.Time      `json:"created_at"`
}

type Recipient struct {
	ID         int64  `json:"id"`
	CampaignID int64  `json:"campaign_id"`
	Email      string `json:"email"`
	Name       string `json:"name"`
}