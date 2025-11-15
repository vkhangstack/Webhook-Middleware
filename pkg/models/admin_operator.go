package models

import "time"

// AdminOperator represents an admin operator in the system
type AdminOperator struct {
	ID        string    `json:"id"`
	ZaloID    string    `json:"zalo_id"`
	Name      string    `json:"name"`
	AvatarURL string    `json:"avatar_url"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
