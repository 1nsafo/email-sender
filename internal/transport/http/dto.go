package http

type CreateCampaignRequest struct {
	Name    string `json:"name"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

type AddRecipientsRequest struct {
	Recipients []RecipientDTO `json:"recipients"`
}

type RecipientDTO struct {
	Email string `json:"email"`
	Name  string `json:"name"`
}

type CampaignResponse struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Subject    string `json:"subject"`
	Status     string `json:"status"`
	TotalCount int    `json:"total_count"`
	SentCount  int    `json:"sent_count"`
	FailCount  int    `json:"fail_count"`
}

type StatsResponse struct {
	Pending    int `json:"pending"`
	Sending    int `json:"sending"`
	Sent       int `json:"sent"`
	Failed     int `json:"failed"`
	DeadLetter int `json:"dead_letter"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}