package repository

import (
	"context"
	"testing"

	_ "github.com/lib/pq"
	"github.com/choiruladamm/url-shortener/internal/models"
	"github.com/google/uuid"
)

func TestUserRepository_Create(t *testing.T) {
	db := skipIfNoDB(t)
	defer db.Close()

	repo := NewUserRepository(db)

	user := &models.User{
		Email:    "test_" + uuid.New().String() + "@example.com",
		Password: "hashedpassword",
	}

	err := repo.Create(context.Background(), user)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if user.ID == uuid.Nil {
		t.Error("User ID should not be nil after Create()")
	}
}

func TestUserRepository_FindByEmail(t *testing.T) {
	db := skipIfNoDB(t)
	defer db.Close()

	repo := NewUserRepository(db)

	// Create test user
	testEmail := "findtest_" + uuid.New().String() + "@example.com"
	user := &models.User{
		Email:    testEmail,
		Password: "hashedpassword",
	}

	err := repo.Create(context.Background(), user)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	// Find by email
	found, err := repo.FindByEmail(context.Background(), testEmail)
	if err != nil {
		t.Fatalf("FindByEmail() error = %v", err)
	}

	if found.Email != testEmail {
		t.Errorf("Email = %v, want %v", found.Email, testEmail)
	}
}

func TestUserRepository_FindByEmail_NotFound(t *testing.T) {
	db := skipIfNoDB(t)
	defer db.Close()

	repo := NewUserRepository(db)

	_, err := repo.FindByEmail(context.Background(), "notexist@example.com")
	if err == nil {
		t.Error("FindByEmail() expected error for non-existent user")
	}
	if err != ErrUserNotFound {
		t.Errorf("Expected ErrUserNotFound, got %v", err)
	}
}

func TestUserRepository_FindByID(t *testing.T) {
	db := skipIfNoDB(t)
	defer db.Close()

	repo := NewUserRepository(db)

	// Create test user
	testUser := &models.User{
		Email:    "findbyid_" + uuid.New().String() + "@example.com",
		Password: "hashedpassword",
	}

	err := repo.Create(context.Background(), testUser)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	// Find by ID
	found, err := repo.FindByID(context.Background(), testUser.ID)
	if err != nil {
		t.Fatalf("FindByID() error = %v", err)
	}

	if found.ID != testUser.ID {
		t.Errorf("ID = %v, want %v", found.ID, testUser.ID)
	}
}

func TestUserRepository_EmailExists(t *testing.T) {
	db := skipIfNoDB(t)
	defer db.Close()

	repo := NewUserRepository(db)

	email := "duplicate_" + uuid.New().String() + "@example.com"

	// First create should succeed
	user1 := &models.User{
		Email:    email,
		Password: "password1",
	}
	err := repo.Create(context.Background(), user1)
	if err != nil {
		t.Fatalf("First Create() error = %v", err)
	}

	// Second create with same email should fail
	user2 := &models.User{
		Email:    email,
		Password: "password2",
	}
	err = repo.Create(context.Background(), user2)
	if err == nil {
		t.Error("Second Create() expected error for duplicate email")
	}
	if err != ErrEmailExists {
		t.Errorf("Expected ErrEmailExists, got %v", err)
	}
}
