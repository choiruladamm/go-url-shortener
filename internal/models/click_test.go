package models

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestClick_Struct(t *testing.T) {
	urlID := uuid.New()
	click := &Click{
		ID:        uuid.New(),
		URLID:     urlID,
		ClickedAt: time.Now(),
		IPAddress: "192.168.1.1",
		UserAgent: "Mozilla/5.0",
	}

	if click.URLID != urlID {
		t.Errorf("URLID = %v, want %v", click.URLID, urlID)
	}
	if click.IPAddress != "192.168.1.1" {
		t.Errorf("IPAddress = %v, want %v", click.IPAddress, "192.168.1.1")
	}
	if click.UserAgent != "Mozilla/5.0" {
		t.Errorf("UserAgent = %v, want %v", click.UserAgent, "Mozilla/5.0")
	}
	if click.ClickedAt.IsZero() {
		t.Errorf("ClickedAt = %v, want non-zero", click.ClickedAt)
	}
	if click.ID.String() == uuid.Nil.String() {
		t.Errorf("ID = %v, want non-zero", click.ID)
	}
}

func TestClickStats_Struct(t *testing.T) {
	urlID := uuid.New()
	stats := &ClickStats{
		URLID:       urlID,
		ShortCode:   "abc123",
		TotalClicks: 100,
		RecentClicks: []Click{
			{
				ID:        uuid.New(),
				URLID:     urlID,
				ClickedAt: time.Now(),
				IPAddress: "192.168.1.1",
			},
		},
	}

	if stats.TotalClicks != 100 {
		t.Errorf("TotalClicks = %v, want %v", stats.TotalClicks, 100)
	}
	if len(stats.RecentClicks) != 1 {
		t.Errorf("RecentClicks length = %v, want %v", len(stats.RecentClicks), 1)
	}
	if stats.URLID != urlID {
		t.Errorf("URLID = %v, want %v", stats.URLID, urlID)
	}
	if stats.ShortCode != "abc123" {
		t.Errorf("ShortCode = %v, want %v", stats.ShortCode, "abc123")
	}
}
