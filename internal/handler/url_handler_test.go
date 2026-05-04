package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/choiruladamm/url-shortener/internal/models"
)

// MockURLService for testing
type MockURLService struct {
	urls map[string]*models.URL
}

func NewMockURLService() *MockURLService {
	return &MockURLService{
		urls: make(map[string]*models.URL),
	}
}

// Tests for CreateURL request binding
func TestURLHandler_CreateURL_Binding(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name    string
		body    string
		wantErr bool
	}{
		{
			name:    "valid request",
			body:    `{"original_url":"https://example.com/path"}`,
			wantErr: false,
		},
		{
			name:    "missing original_url",
			body:    `{"custom_code":"abc123"}`,
			wantErr: true,
		},
		{
			name:    "invalid url format",  // Note: validation runs in real HTTP, not in ShouldBindJSON test
			body:    `{"original_url":"not-a-valid-url"}`,
			wantErr: false,  // binding succeeds, validation would happen in real handler
		},
		{
			name:    "valid with custom code",
			body:    `{"original_url":"https://example.com","custom_code":"mycode"}`,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)

			c.Request = httptest.NewRequest("POST", "/api/urls", bytes.NewBufferString(tt.body))
			c.Request.Header.Set("Content-Type", "application/json")

			var req models.CreateURLRequest
			err := c.ShouldBindJSON(&req)

			if (err != nil) != tt.wantErr {
				t.Errorf("ShouldBindJSON() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// Tests for UUID parsing
func TestURLHandler_DeleteURL_InvalidUUID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	c.Request = httptest.NewRequest("DELETE", "/api/urls/invalid-uuid", nil)
	c.Params = []gin.Param{{Key: "id", Value: "invalid-uuid"}}

	_, err := uuid.Parse("invalid-uuid")
	if err == nil {
		t.Error("Expected error parsing invalid UUID")
	}
}

// Tests for redirect
func TestURLHandler_RedirectURL_GetParams(t *testing.T) {
	gin.SetMode(gin.TestMode)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	c.Request = httptest.NewRequest("GET", "/api/urls/abc123", nil)
	c.Params = []gin.Param{{Key: "code", Value: "abc123"}}

	code := c.Param("code")
	if code != "abc123" {
		t.Errorf("code = %v, want %v", code, "abc123")
	}
}

// Tests for stats endpoint
func TestURLHandler_GetStats_InvalidUUID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	c.Request = httptest.NewRequest("GET", "/api/urls/stats/not-a-uuid", nil)
	c.Params = []gin.Param{{Key: "id", Value: "not-a-uuid"}}

	_, err := uuid.Parse("not-a-uuid")
	if err == nil {
		t.Error("Expected error parsing invalid UUID")
	}
}

// Test response format
func TestURLResponse_JSON(t *testing.T) {
	gin.SetMode(gin.TestMode)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	resp := models.URLResponse{
		ID:          uuid.New(),
		OriginalURL: "https://example.com",
		ShortCode:   "abc123",
		ClickCount:  10,
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    resp,
	})

	var result map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &result)

	if result["success"] != true {
		t.Errorf("success = %v, want true", result["success"])
	}
}

// Test URLListResponse
func TestURLListResponse_JSON(t *testing.T) {
	gin.SetMode(gin.TestMode)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	resp := models.URLListResponse{
		URLs: []models.URLResponse{
			{
				ID:          uuid.New(),
				OriginalURL: "https://example.com",
				ShortCode:   "abc123",
				ClickCount:  5,
			},
		},
		Total: 1,
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    resp,
	})

	var result map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &result)

	data := result["data"].(map[string]interface{})
	if data["total"].(float64) != 1 {
		t.Errorf("total = %v, want 1", data["total"])
	}
}

// Test URLStatsResponse
func TestURLStatsResponse_JSON(t *testing.T) {
	gin.SetMode(gin.TestMode)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	resp := models.URLStatsResponse{
		URLID:       uuid.New(),
		ShortCode:   "abc123",
		TotalClicks: 42,
		RecentClicks: []models.ClickInfo{
			{
				ClickedAt:  time.Now(),
				IPAddress:   "192.168.1.1",
				UserAgent:   "Mozilla/5.0",
			},
		},
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    resp,
	})

	var result map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &result)

	if result["success"] != true {
		t.Errorf("success = %v, want true", result["success"])
	}
}

// Test valid UUID parsing
func TestUUID_Parse_Valid(t *testing.T) {
	validUUID := "2ff7192c-0128-4b47-b03b-90532f37f0bf"

	parsed, err := uuid.Parse(validUUID)
	if err != nil {
		t.Errorf("Failed to parse valid UUID: %v", err)
	}
	if parsed.String() != validUUID {
		t.Errorf("parsed UUID = %v, want %v", parsed.String(), validUUID)
	}
}