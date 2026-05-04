package response

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

// APIResponse is the standard success response structure
// @Description Standard API success response with success flag and data
type APIResponse struct {
	Success bool        `json:"success" example:"true"`
	Data    interface{} `json:"data,omitempty"`
	Meta    *Meta       `json:"meta,omitempty"`
}

// Meta contains pagination or additional metadata
// @Description Pagination and metadata fields
type Meta struct {
	Total   int `json:"total,omitempty" example:"100"`
	Page    int `json:"page,omitempty" example:"1"`
	PerPage int `json:"per_page,omitempty" example:"20"`
}

// ErrorDetail contains error information
// @Description Error detail with code, message and optional details
type ErrorDetail struct {
	Code    string   `json:"code" example:"VALIDATION_ERROR"`
	Message string   `json:"message" example:"validation failed"`
	Details []string `json:"details,omitempty" example:"[\"email: is required\"]"`
}

// ErrorResponse is the standard error response structure
// @Description Standard API error response with error details
type ErrorResponse struct {
	Success bool        `json:"success" example:"false"`
	Error   ErrorDetail `json:"error"`
}

// Success sends a successful JSON response
// Usage: response.Success(c, http.StatusOK, data)
func Success(c *gin.Context, status int, data interface{}) {
	c.JSON(status, APIResponse{
		Success: true,
		Data:    data,
	})
}

// SuccessWithMeta sends a successful response with pagination metadata
// Usage: response.SuccessWithMeta(c, http.StatusOK, data, &response.Meta{Total: 100, Page: 1})
func SuccessWithMeta(c *gin.Context, status int, data interface{}, meta *Meta) {
	c.JSON(status, APIResponse{
		Success: true,
		Data:    data,
		Meta:    meta,
	})
}

// Error sends an error JSON response
// Usage: response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "validation failed", details)
func Error(c *gin.Context, status int, code string, message string, details ...string) {
	c.JSON(status, ErrorResponse{
		Success: false,
		Error: ErrorDetail{
			Code:    code,
			Message: message,
			Details: details,
		},
	})
}

// ValidationError is a helper for 400 validation errors
// Usage: response.ValidationError(c, ["email: required", "password: too short"])
func ValidationError(c *gin.Context, details ...string) {
	Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "validation failed", details...)
}

// Unauthorized is a helper for 401 errors
// Usage: response.Unauthorized(c, "invalid or expired token")
func Unauthorized(c *gin.Context, message string) {
	Error(c, http.StatusUnauthorized, "UNAUTHORIZED", message)
}

// Forbidden is a helper for 403 errors
// Usage: response.Forbidden(c, "access denied")
func Forbidden(c *gin.Context, message string) {
	Error(c, http.StatusForbidden, "FORBIDDEN", message)
}

// NotFound is a helper for 404 errors
// Usage: response.NotFound(c, "url not found")
func NotFound(c *gin.Context, message string) {
	Error(c, http.StatusNotFound, "NOT_FOUND", message)
}

// Conflict is a helper for 409 errors
// Usage: response.Conflict(c, "short code already exists")
func Conflict(c *gin.Context, message string) {
	Error(c, http.StatusConflict, "CONFLICT", message)
}

// InternalError is a helper for 500 errors
// Usage: response.InternalError(c, "failed to process request")
func InternalError(c *gin.Context, message string) {
	Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", message)
}

// NoContent sends a 204 No Content response
// Usage: response.NoContent(c)
func NoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

// ValidationErrorFromGin converts Gin binding errors to validation response
func ValidationErrorFromGin(c *gin.Context, err error) {
	var details []string

	if validationErrors, ok := err.(validator.ValidationErrors); ok {
		for _, e := range validationErrors {
			details = append(details, formatFieldError(e))
		}
	} else {
		details = append(details, err.Error())
	}

	Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "validation failed", details...)
}

func formatFieldError(e validator.FieldError) string {
	// Use StructNamespace which includes parent struct path
	// Extract just the field name (last part after dot)
	namespace := e.StructNamespace()
	field := namespace
	if idx := strings.LastIndex(namespace, "."); idx != -1 {
		field = namespace[idx+1:]
	}

	// Map known Go field names to JSON names
	fieldMap := map[string]string{
		"OriginalURL": "original_url",
		"CustomCode":  "custom_code",
		"ExpiresAt":   "expires_at",
		"ShortCode":    "short_code",
		"ClickCount":   "click_count",
		"UserID":       "user_id",
		"CreatedAt":    "created_at",
	}
	if mapped, ok := fieldMap[field]; ok {
		field = mapped
	} else {
		// Fallback: lowercase first rune only
		if len(field) > 0 && field[0] >= 'A' && field[0] <= 'Z' {
			field = string(rune(field[0]+32)) + field[1:]
		}
	}

	switch e.Tag() {
	case "required":
		return field + ": is required"
	case "email":
		return field + ": must be a valid email address"
	case "min":
		return field + ": must be at least " + e.Param() + " characters"
	case "max":
		return field + ": must be at most " + e.Param() + " characters"
	case "url":
		return field + ": must be a valid URL"
	default:
		return field + ": invalid"
	}
}

func toSnakeCase(s string) string {
	// Add underscore before uppercase that follows lowercase (word boundary)
	// Don't split consecutive uppercase (acronyms like URL)
	var result []rune
	for i, r := range s {
		if r >= 'A' && r <= 'Z' {
			if i > 0 && result[len(result)-1] >= 'a' && result[len(result)-1] <= 'z' {
				result = append(result, '_')
			}
			result = append(result, r+32) // lowercase
		} else {
			result = append(result, r)
		}
	}
	return string(result)
}
