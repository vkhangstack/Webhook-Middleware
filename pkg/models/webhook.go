package models

import (
	"time"
)

// WebhookEvent represents an incoming webhook event
type WebhookEvent struct {
	ID        *string                `json:"id,omitempty"`
	Type      string                 `json:"type"`
	Timestamp *time.Time             `json:"timestamp,omitempty"`
	Data      map[string]interface{} `json:"data"`
}

// WebhookResponse represents the response to a webhook event
type WebhookResponse struct {
	Success     bool   `json:"success"`
	Message     string `json:"message"`
	RequestId   string `json:"requestId,omitempty"`
	RequestTime int64  `json:"requestTime,omitempty"`
}
