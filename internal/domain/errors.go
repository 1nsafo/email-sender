package domain

import "errors"

var (
	ErrCampaignNotFound  = errors.New("campaign not found")
	ErrCampaignNotDraft  = errors.New("campaign is not in draft status")
	ErrNoRecipients      = errors.New("campaign has no recipients")
	ErrMessageNotFound   = errors.New("message not found")
	ErrAlreadySent       = errors.New("message already sent")
)