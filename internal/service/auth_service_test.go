package service

import (
	"context"
	"testing"
	"time"

	"github.com/choiruladamm/url-shortener/internal/models"
	"github.com/choiruladamm/url-shortener/internal/repository"
	"github.com/google/uuid"
)

// MockUserRepository for testing
type MockUserRepository struct {
	users map[string]*models.User
}

func NewMockUserRepository() *MockUserRepository {
	return &MockUserRepository{
		users: make(map[string]*models.User),
	}
}

func (m *MockUserRepository) Create(ctx context.Context, user *models.User) error {
	if _, exists := m.users[user.Email]; exists {
		return repository.ErrEmailExists
	}
	if user.ID == uuid.Nil {
		user.ID = uuid.New()
	}
	user.CreatedAt = time.Now()
	m.users[user.Email] = user
	return nil
}

func (m *MockUserRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	user, exists := m.users[email]
	if !exists {
		return nil, repository.ErrUserNotFound
	}
	return user, nil
}

func (m *MockUserRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	for _, user := range m.users {
		if user.ID == id {
			return user, nil
		}
	}
	return nil, repository.ErrUserNotFound
}

// Tests

func TestAuthService_Register_Success(t *testing.T) {
	mockRepo := NewMockUserRepository()
	svc := NewAuthService(mockRepo, "test-secret", 24*time.Hour)

	// Note: handler validates first, so here we pass valid input
	user, err := svc.Register(context.Background(), "test@example.com", "password123")
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}

	if user.Email != "test@example.com" {
		t.Errorf("Email = %v, want %v", user.Email, "test@example.com")
	}
	if user.ID == uuid.Nil {
		t.Error("ID should not be nil")
	}
}

func TestAuthService_Register_EmailExists(t *testing.T) {
	mockRepo := NewMockUserRepository()
	svc := NewAuthService(mockRepo, "test-secret", 24*time.Hour)

	// First registration
	_, err := svc.Register(context.Background(), "exists@example.com", "password123")
	if err != nil {
		t.Fatalf("First Register() error = %v", err)
	}

	// Duplicate registration
	_, err = svc.Register(context.Background(), "exists@example.com", "password456")
	if err != ErrEmailExists {
		t.Errorf("Expected ErrEmailExists, got %v", err)
	}
}

func TestAuthService_Login_Success(t *testing.T) {
	mockRepo := NewMockUserRepository()
	svc := NewAuthService(mockRepo, "test-secret", 24*time.Hour)

	// Register first
	_, err := svc.Register(context.Background(), "login@example.com", "password123")
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}

	// Login
	token, expiresAt, err := svc.Login(context.Background(), "login@example.com", "password123")
	if err != nil {
		t.Fatalf("Login() error = %v", err)
	}

	if token == "" {
		t.Error("Token should not be empty")
	}
	if expiresAt.Before(time.Now()) {
		t.Error("ExpiresAt should be in the future")
	}
}

func TestAuthService_Login_InvalidEmail(t *testing.T) {
	mockRepo := NewMockUserRepository()
	svc := NewAuthService(mockRepo, "test-secret", 24*time.Hour)

	_, _, err := svc.Login(context.Background(), "nonexistent@example.com", "password123")
	if err != ErrInvalidCredentials {
		t.Errorf("Expected ErrInvalidCredentials, got %v", err)
	}
}

func TestAuthService_Login_InvalidPassword(t *testing.T) {
	mockRepo := NewMockUserRepository()
	svc := NewAuthService(mockRepo, "test-secret", 24*time.Hour)

	// Register
	svc.Register(context.Background(), "user@example.com", "correctpassword")

	// Login with wrong password
	_, _, err := svc.Login(context.Background(), "user@example.com", "wrongpassword")
	if err != ErrInvalidCredentials {
		t.Errorf("Expected ErrInvalidCredentials, got %v", err)
	}
}

func TestAuthService_ValidateToken_Success(t *testing.T) {
	mockRepo := NewMockUserRepository()
	svc := NewAuthService(mockRepo, "test-secret", 24*time.Hour)

	// Register and get token
	svc.Register(context.Background(), "validate@example.com", "password123")
	token, _, _ := svc.Login(context.Background(), "validate@example.com", "password123")

	// Validate token
	claims, err := svc.ValidateToken(token)
	if err != nil {
		t.Fatalf("ValidateToken() error = %v", err)
	}

	if claims.Email != "validate@example.com" {
		t.Errorf("Email = %v, want %v", claims.Email, "validate@example.com")
	}
}

func TestAuthService_ValidateToken_Invalid(t *testing.T) {
	mockRepo := NewMockUserRepository()
	svc := NewAuthService(mockRepo, "test-secret", 24*time.Hour)

	_, err := svc.ValidateToken("invalid-token")
	if err == nil {
		t.Error("ValidateToken() expected error for invalid token")
	}
}

func TestAuthService_ValidateToken_WrongSecret(t *testing.T) {
	mockRepo := NewMockUserRepository()
	svc1 := NewAuthService(mockRepo, "secret-1", 24*time.Hour)
	svc2 := NewAuthService(mockRepo, "secret-2", 24*time.Hour)

	// Register with svc1
	svc1.Register(context.Background(), "secret@example.com", "password123")

	// Generate token with svc1
	token, _, _ := svc1.Login(context.Background(), "secret@example.com", "password123")

	// Validate with svc2 (different secret) should fail
	_, err := svc2.ValidateToken(token)
	if err == nil {
		t.Error("ValidateToken() should fail with wrong secret")
	}
}

func TestAuthService_GetUserByID_Success(t *testing.T) {
	mockRepo := NewMockUserRepository()
	svc := NewAuthService(mockRepo, "test-secret", 24*time.Hour)

	// Register user
	user, _ := svc.Register(context.Background(), "getuser@example.com", "password123")

	// Get by ID
	found, err := svc.GetUserByID(context.Background(), user.ID)
	if err != nil {
		t.Fatalf("GetUserByID() error = %v", err)
	}

	if found.Email != "getuser@example.com" {
		t.Errorf("Email = %v, want %v", found.Email, "getuser@example.com")
	}
}

func TestAuthService_GetUserByID_NotFound(t *testing.T) {
	mockRepo := NewMockUserRepository()
	svc := NewAuthService(mockRepo, "test-secret", 24*time.Hour)

	_, err := svc.GetUserByID(context.Background(), uuid.New())
	if err == nil {
		t.Error("GetUserByID() expected error for non-existent user")
	}
}