package models

import (
	"time"

	"github.com/google/uuid"
)

type Click struct {
	ID         uuid.UUID `json:"id"`
	URLID      uuid.UUID `json:"url_id"`
	ClickedAt  time.Time `json:"clicked_at"`
	IPAddress  string    `json:"ip_address"`
	UserAgent  string    `json:"user_agent"`
}

type ClickStats struct {
	URLID       uuid.UUID `json:"url_id"`
	ShortCode   string    `json:"short_code"`
	TotalClicks int       `json:"total_clicks"`
	RecentClicks []Click  `json:"recent_clicks"`
}

type URLWithStats struct {
	URLResponse
	TotalClicks int `json:"total_clicks"`
}