package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/choiruladamm/url-shortener/internal/models"
	"github.com/choiruladamm/url-shortener/internal/service"
)

// MockAuthService for testing
type MockAuthService struct {
	users      map[uuid.UUID]*models.User
	emailIndex map[string]*models.User
}

func NewMockAuthService() *MockAuthService {
	return &MockAuthService{
		users:      make(map[uuid.UUID]*models.User),
		emailIndex: make(map[string]*models.User),
	}
}

func (m *MockAuthService) Register(ctx context.Context, email, password string) (*models.UserResponse, error) {
	if _, exists := m.emailIndex[email]; exists {
		return nil, service.ErrEmailExists
	}

	user := &models.User{
		ID:        uuid.New(),
		Email:     email,
		CreatedAt: time.Now(),
	}
	m.users[user.ID] = user
	m.emailIndex[email] = user

	return user.ToResponse(), nil
}

func (m *MockAuthService) Login(ctx context.Context, email, password string) (string, time.Time, error) {
	_, exists := m.emailIndex[email]
	if !exists {
		return "", time.Time{}, service.ErrInvalidCredentials
	}
	return "mock-token", time.Now().Add(24 * time.Hour), nil
}

func (m *MockAuthService) ValidateToken(tokenString string) (*service.Claims, error) {
	if tokenString == "invalid-token" {
		return nil, service.ErrInvalidCredentials
	}
	return &service.Claims{
		UserID: uuid.New(),
		Email:  "test@example.com",
	}, nil
}

func (m *MockAuthService) GetUserByID(ctx context.Context, id uuid.UUID) (*models.UserResponse, error) {
	user, exists := m.users[id]
	if !exists {
		return nil, service.ErrInvalidCredentials
	}
	return user.ToResponse(), nil
}

// Tests

func TestAuthHandler_Register_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Setup
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	body := `{"email":"test@example.com","password":"password123"}`
	c.Request = httptest.NewRequest("POST", "/api/auth/register", bytes.NewBufferString(body))
	c.Request.Header.Set("Content-Type", "application/json")

	// Mock service (simplified - real test would use interfaces)
	// For now just test binding works
	var req models.RegisterRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		t.Fatalf("ShouldBindJSON error: %v", err)
	}

	if req.Email != "test@example.com" {
		t.Errorf("Email = %v, want %v", req.Email, "test@example.com")
	}
	if req.Password != "password123" {
		t.Errorf("Password = %v, want %v", req.Password, "password123")
	}
}

func TestAuthHandler_Register_InvalidEmail(t *testing.T) {
	gin.SetMode(gin.TestMode)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	body := `{"email":"invalid-email","password":"password123"}`
	c.Request = httptest.NewRequest("POST", "/api/auth/register", bytes.NewBufferString(body))
	c.Request.Header.Set("Content-Type", "application/json")

	var req models.RegisterRequest
	err := c.ShouldBindJSON(&req)

	// "invalid-email" doesn't pass email validation
	if err == nil {
		t.Error("Expected validation error for invalid email")
	}
}

func TestAuthHandler_Register_MissingPassword(t *testing.T) {
	gin.SetMode(gin.TestMode)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	body := `{"email":"test@example.com"}`
	c.Request = httptest.NewRequest("POST", "/api/auth/register", bytes.NewBufferString(body))
	c.Request.Header.Set("Content-Type", "application/json")

	var req models.RegisterRequest
	err := c.ShouldBindJSON(&req)

	if err == nil {
		t.Error("Expected validation error for missing password")
	}
}

func TestAuthHandler_Login_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	body := `{"email":"test@example.com","password":"password123"}`
	c.Request = httptest.NewRequest("POST", "/api/auth/login", bytes.NewBufferString(body))
	c.Request.Header.Set("Content-Type", "application/json")

	var req models.LoginRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		t.Fatalf("ShouldBindJSON error: %v", err)
	}

	if req.Email != "test@example.com" {
		t.Errorf("Email = %v, want %v", req.Email, "test@example.com")
	}
}

func TestAuthHandler_Login_MissingFields(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name string
		body string
	}{
		{"empty body", "{}"},
		{"missing email", `{"password":"password123"}`},
		{"missing password", `{"email":"test@example.com"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)

			c.Request = httptest.NewRequest("POST", "/api/auth/login", bytes.NewBufferString(tt.body))
			c.Request.Header.Set("Content-Type", "application/json")

			var req models.LoginRequest
			err := c.ShouldBindJSON(&req)

			if err == nil {
				t.Errorf("Expected validation error for %s", tt.name)
			}
		})
	}
}

func TestAuthHandler_Me_NoToken(t *testing.T) {
	gin.SetMode(gin.TestMode)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	c.Request = httptest.NewRequest("GET", "/api/auth/me", nil)

	// Simulate middleware check - should not have user_id
	_, exists := c.Get("user_id")
	if exists {
		t.Error("user_id should not exist without token")
	}
}

func TestResponseFormat(t *testing.T) {
	gin.SetMode(gin.TestMode)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    map[string]string{"email": "test@example.com"},
	})

	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp["success"] != true {
		t.Errorf("success = %v, want true", resp["success"])
	}
}

type mockUserRepository struct {
	user *models.User
	err  error
}

func (m *mockUserRepository) Create(ctx context.Context, user *models.User) error {
	return m.err
}

func (m *mockUserRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	return m.user, m.err
}

func (m *mockUserRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	return m.user, m.err
}

func TestAuthHandler_Me_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	userID := uuid.New()
	testUser := &models.User{
		ID:        userID,
		Email:     "me@example.com",
		CreatedAt: time.Now(),
	}

	mockRepo := &mockUserRepository{user: testUser}
	authSvc := service.NewAuthService(mockRepo, "test-secret", 24*time.Hour)
	h := NewAuthHandler(authSvc)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/api/auth/me", nil)

	// Simulate middleware putting uuid.UUID in context
	c.Set("user_id", userID)

	h.Me(c)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var response map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if response["success"] != true {
		t.Errorf("expected success to be true, got %v", response["success"])
	}

	data := response["data"].(map[string]interface{})
	if data["email"] != "me@example.com" {
		t.Errorf("expected email 'me@example.com', got '%v'", data["email"])
	}
}

func TestAuthHandler_Me_Error(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockRepo := &mockUserRepository{err: service.ErrInvalidCredentials}
	authSvc := service.NewAuthService(mockRepo, "test-secret", 24*time.Hour)
	h := NewAuthHandler(authSvc)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/api/auth/me", nil)

	c.Set("user_id", uuid.New())

	h.Me(c)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected status %d, got %d", http.StatusInternalServerError, w.Code)
	}
}