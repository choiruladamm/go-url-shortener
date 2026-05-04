package models

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
)

type URL struct {
	ID          uuid.UUID    `json:"id" example:"550e8400-e29b-41d4-a716-446655440000"`
	UserID      uuid.UUID    `json:"user_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	OriginalURL string       `json:"original_url" example:"https://example.com/very/long/url"`
	ShortCode   string       `json:"short_code" example:"abc123"`
	ExpiresAt   sql.NullTime `json:"expires_at" example:"2024-12-31T23:59:59Z"` // NULL handling
	ClickCount  int          `json:"click_count" example:"42"`
	IsDeleted   bool         `json:"is_deleted" example:"false"`
	CreatedAt   time.Time    `json:"created_at" example:"2024-01-15T10:30:00Z"`
}

// URLResponse URL response for API
// @Description URL details with short code and click count
type URLResponse struct {
	ID          uuid.UUID  `json:"id" example:"550e8400-e29b-41d4-a716-446655440000"`
	OriginalURL string     `json:"original_url" example:"https://example.com/very/long/url"`
	ShortCode   string     `json:"short_code" example:"abc123"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty" example:"2024-12-31T23:59:59Z"` // omitempty if nil
	ClickCount  int        `json:"click_count" example:"42"`
	CreatedAt   time.Time  `json:"created_at" example:"2024-01-15T10:30:00Z"`
}

func (u *URL) ToResponse() *URLResponse {
	resp := &URLResponse{
		ID:          u.ID,
		OriginalURL: u.OriginalURL,
		ShortCode:   u.ShortCode,
		ClickCount:  u.ClickCount,
		CreatedAt:   u.CreatedAt,
	}
	if u.ExpiresAt.Valid {
		resp.ExpiresAt = &u.ExpiresAt.Time
	}
	return resp
}

func ToResponses(urls []*URL) []URLResponse {
	responses := make([]URLResponse, len(urls))
	for i, url := range urls {
		responses[i] = *url.ToResponse()
	}
	return responses
}

// CreateURLRequest request body for creating short URL
// @Description Create URL request with original URL and optional custom code
type CreateURLRequest struct {
	OriginalURL string  `json:"original_url" binding:"required" example:"https://example.com/very/long/url"`
	CustomCode  string  `json:"custom_code" example:"mycode"` // optional
	ExpiresAt   *string `json:"expires_at" example:"2024-12-31T23:59:59Z"` // RFC3339 format, optional
}

// UpdateURLRequest request body for updating URL
// @Description Update URL request with optional fields
type UpdateURLRequest struct {
	OriginalURL *string `json:"original_url" example:"https://newexample.com/url"`
	CustomCode  *string `json:"custom_code" example:"newcode"`
	ExpiresAt   *string `json:"expires_at" example:"2025-12-31T23:59:59Z"`
}

// URLListResponse list of URLs with total count
// @Description List response containing URLs array and total count
type URLListResponse struct {
	URLs  []URLResponse `json:"urls"`
	Total int            `json:"total" example:"10"`
}

// ClickInfo click information with timestamp and metadata
// @Description Click event details including timestamp, IP and user agent
type ClickInfo struct {
	ClickedAt time.Time `json:"clicked_at" example:"2024-01-15T14:30:00Z"`
	IPAddress string    `json:"ip_address" example:"192.168.1.1"`
	UserAgent string    `json:"user_agent,omitempty" example:"Mozilla/5.0..."`
}

// URLStatsResponse URL statistics with recent clicks
// @Description URL stats including total clicks and recent click history
type URLStatsResponse struct {
	URLID        uuid.UUID   `json:"url_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	ShortCode    string      `json:"short_code" example:"abc123"`
	TotalClicks  int         `json:"total_clicks" example:"42"`
	RecentClicks []ClickInfo `json:"recent_clicks"`
}
