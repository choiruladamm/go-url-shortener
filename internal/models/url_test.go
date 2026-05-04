package models

import (
	"database/sql"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestURL_ToResponse(t *testing.T) {
	now := time.Now()
	url := &URL{
		ID:          uuid.New(),
		UserID:      uuid.New(),
		OriginalURL: "https://example.com/very/long/path",
		ShortCode:   "abc123",
		ExpiresAt:   sql.NullTime{Time: now.Add(24 * time.Hour), Valid: true},
		ClickCount:  42,
		IsDeleted:   false,
		CreatedAt:   now,
	}

	resp := url.ToResponse()

	if resp.OriginalURL != url.OriginalURL {
		t.Errorf("OriginalURL = %v, want %v", resp.OriginalURL, url.OriginalURL)
	}
	if resp.ShortCode != url.ShortCode {
		t.Errorf("ShortCode = %v, want %v", resp.ShortCode, url.ShortCode)
	}
	if resp.ClickCount != url.ClickCount {
		t.Errorf("ClickCount = %v, want %v", resp.ClickCount, url.ClickCount)
	}
	if resp.ExpiresAt == nil {
		t.Error("ExpiresAt should not be nil when set")
	}
}

func TestURL_ToResponse_NoExpiry(t *testing.T) {
	url := &URL{
		ID:          uuid.New(),
		OriginalURL: "https://example.com",
		ShortCode:   "abc123",
		ExpiresAt:   sql.NullTime{Valid: false},
		CreatedAt:   time.Now(),
	}

	resp := url.ToResponse()

	if resp.ExpiresAt != nil {
		t.Error("ExpiresAt should be nil when not set")
	}
}