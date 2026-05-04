package repository

import (
	"context"
	"database/sql"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/choiruladamm/url-shortener/internal/models"
	"github.com/google/uuid"
)

func TestURLRepository_Create(t *testing.T) {
	db := skipIfNoDB(t)
	defer db.Close()

	repo := NewURLRepository(db)
	userRepo := NewUserRepository(db)

	// Create test user first
	testUser := &models.User{
		Email:    "urlcreate_" + uuid.New().String() + "@example.com",
		Password: "hashedpassword",
	}
	userRepo.Create(context.Background(), testUser)

	// Create URL
	url := &models.URL{
		UserID:      testUser.ID,
		OriginalURL: "https://example.com/very/long/path",
		ShortCode:   "test_" + uuid.New().String()[:7],
	}

	err := repo.Create(context.Background(), url)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if url.ID == uuid.Nil {
		t.Error("URL ID should not be nil after Create()")
	}
}

func TestURLRepository_FindByShortCode(t *testing.T) {
	db := skipIfNoDB(t)
	defer db.Close()

	repo := NewURLRepository(db)
	userRepo := NewUserRepository(db)

	// Create test user and URL
	testUser := &models.User{
		Email:    "urlshort_" + uuid.New().String() + "@example.com",
		Password: "hashedpassword",
	}
	userRepo.Create(context.Background(), testUser)

	shortCode := "find_" + uuid.New().String()[:7]
	url := &models.URL{
		UserID:      testUser.ID,
		OriginalURL: "https://example.com/test",
		ShortCode:   shortCode,
	}
	repo.Create(context.Background(), url)

	// Find by short code
	found, err := repo.FindByShortCode(context.Background(), shortCode)
	if err != nil {
		t.Fatalf("FindByShortCode() error = %v", err)
	}

	if found.ShortCode != shortCode {
		t.Errorf("ShortCode = %v, want %v", found.ShortCode, shortCode)
	}
}

func TestURLRepository_FindByShortCode_Expired(t *testing.T) {
	db := skipIfNoDB(t)
	defer db.Close()

	repo := NewURLRepository(db)
	userRepo := NewUserRepository(db)

	// Create test user
	testUser := &models.User{
		Email:    "urlexpire_" + uuid.New().String() + "@example.com",
		Password: "hashedpassword",
	}
	userRepo.Create(context.Background(), testUser)

	// Create URL with past expiration
	shortCode := "expire_" + uuid.New().String()[:7]
	url := &models.URL{
		UserID:      testUser.ID,
		OriginalURL: "https://example.com/expired",
		ShortCode:   shortCode,
		ExpiresAt:   sql.NullTime{Time: time.Now().Add(-24 * time.Hour), Valid: true}, // Expired yesterday
	}
	repo.Create(context.Background(), url)

	// Repository should still find the URL (expiration check is service layer responsibility)
	found, err := repo.FindByShortCode(context.Background(), shortCode)
	if err != nil {
		t.Errorf("FindByShortCode() unexpected error: %v", err)
	}
	if found == nil {
		t.Error("FindByShortCode() should return URL even if expired - service layer handles expiration")
	}
}

func TestURLRepository_FindByUserID(t *testing.T) {
	db := skipIfNoDB(t)
	defer db.Close()

	repo := NewURLRepository(db)
	userRepo := NewUserRepository(db)

	// Create test user
	testUser := &models.User{
		Email:    "urllist_" + uuid.New().String() + "@example.com",
		Password: "hashedpassword",
	}
	userRepo.Create(context.Background(), testUser)

	// Create multiple URLs
	for i := 0; i < 3; i++ {
		url := &models.URL{
			UserID:      testUser.ID,
			OriginalURL: "https://example.com/page" + string(rune('a'+i)),
			ShortCode:   "list_" + uuid.New().String()[:7],
		}
		repo.Create(context.Background(), url)
	}

	// List URLs for user
	urls, err := repo.FindByUserID(context.Background(), testUser.ID)
	if err != nil {
		t.Fatalf("FindByUserID() error = %v", err)
	}

	if len(urls) < 3 {
		t.Errorf("Expected at least 3 URLs, got %v", len(urls))
	}
}

func TestURLRepository_Delete(t *testing.T) {
	db := skipIfNoDB(t)
	defer db.Close()

	repo := NewURLRepository(db)
	userRepo := NewUserRepository(db)

	// Create test user and URL
	testUser := &models.User{
		Email:    "urldelete_" + uuid.New().String() + "@example.com",
		Password: "hashedpassword",
	}
	userRepo.Create(context.Background(), testUser)

	url := &models.URL{
		UserID:      testUser.ID,
		OriginalURL: "https://example.com/delete",
		ShortCode:   "del_" + uuid.New().String()[:7],
	}
	repo.Create(context.Background(), url)

	// Soft delete
	err := repo.Delete(context.Background(), url.ID)
	if err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	// Find should return error
	_, err = repo.FindByID(context.Background(), url.ID)
	if err != ErrURLNotFound {
		t.Errorf("Expected ErrURLNotFound after delete, got %v", err)
	}
}

func TestURLRepository_IncrementClickCount(t *testing.T) {
	db := skipIfNoDB(t)
	defer db.Close()

	repo := NewURLRepository(db)
	userRepo := NewUserRepository(db)

	// Create test user and URL
	testUser := &models.User{
		Email:    "urlclick_" + uuid.New().String() + "@example.com",
		Password: "hashedpassword",
	}
	userRepo.Create(context.Background(), testUser)

	url := &models.URL{
		UserID:      testUser.ID,
		OriginalURL: "https://example.com/click",
		ShortCode:   "click_" + uuid.New().String()[:7],
		ClickCount:  10,
	}
	repo.Create(context.Background(), url)

	// Increment
	err := repo.IncrementClickCount(context.Background(), url.ID)
	if err != nil {
		t.Fatalf("IncrementClickCount() error = %v", err)
	}

	// Verify
	updated, _ := repo.FindByID(context.Background(), url.ID)
	if updated.ClickCount != 1 {
		t.Errorf("ClickCount = %v, want %v", updated.ClickCount, 1)
	}
}
