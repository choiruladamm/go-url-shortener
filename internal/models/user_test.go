package models

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestUser_ToResponse(t *testing.T) {
	user := &User{
		ID:        uuid.New(),
		Email:     "test@example.com",
		Password:  "secret-hash",
		CreatedAt: time.Now(),
	}

	resp := user.ToResponse()

	if resp.Email != user.Email {
		t.Errorf("Email = %v, want %v", resp.Email, user.Email)
	}
	if resp.ID != user.ID {
		t.Errorf("ID = %v, want %v", resp.ID, user.ID)
	}
	if resp.CreatedAt != user.CreatedAt {
		t.Errorf("CreatedAt = %v, want %v", resp.CreatedAt, user.CreatedAt)
	}
}
