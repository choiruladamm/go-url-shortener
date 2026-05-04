package handler

import (
	"errors"
	"net/http"

	"github.com/choiruladamm/url-shortener/internal/models"
	"github.com/choiruladamm/url-shortener/internal/service"
	"github.com/choiruladamm/url-shortener/pkg/response"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type URLHandler struct {
	urlService *service.URLService
}

func NewURLHandler(urlService *service.URLService) *URLHandler {
	return &URLHandler{urlService: urlService}
}

// CreateURL godoc
// @Summary Create a short URL
// @Description Create a new short URL with optional custom code
// @Tags urls
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body models.CreateURLRequest true "URL data"
// @Success 201 {object} response.APIResponse{data=models.URLResponse}
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 409 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/urls [post]
func (h *URLHandler) CreateURL(c *gin.Context) {
	var req models.CreateURLRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationErrorFromGin(c, err)
		return
	}

	userID := c.MustGet("user_id").(uuid.UUID)

	url, err := h.urlService.CreateURL(c.Request.Context(), userID, &req)
	if err != nil {
		if errors.Is(err, service.ErrCodeExists) {
			response.Conflict(c, "short code already exists")
			return
		}
		if errors.Is(err, service.ErrInvalidURL) {
			response.Error(c, http.StatusBadRequest, "INVALID_URL", "invalid URL format")
			return
		}
		response.InternalError(c, "failed to create URL")
		return
	}

	response.Success(c, http.StatusCreated, url)
}

// ListURLs godoc
// @Summary List user's URLs
// @Description Get all URLs created by the authenticated user
// @Tags urls
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.APIResponse{data=models.URLListResponse}
// @Failure 401 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/urls [get]
func (h *URLHandler) ListURLs(c *gin.Context) {
	userID := c.MustGet("user_id").(uuid.UUID)

	urls, err := h.urlService.GetUserURLs(c.Request.Context(), userID)
	if err != nil {
		response.InternalError(c, "failed to list URLs")
		return
	}

	response.Success(c, http.StatusOK, urls)
}

// RedirectURL godoc
// @Summary Redirect to original URL
// @Description Redirect to the original URL and track the click
// @Tags urls
// @Produce json
// @Param code path string true "Short URL code"
// @Success 301 {string} string "Redirect to original URL"
// @Failure 404 {object} response.ErrorResponse "URL not found"
// @Failure 410 {object} response.ErrorResponse "URL has expired"
// @Router /api/urls/{code} [get]
func (h *URLHandler) RedirectURL(c *gin.Context) {
	code := c.Param("code")

url, err := h.urlService.GetURLByCode(c.Request.Context(), code)
	if err != nil {
		if errors.Is(err, service.ErrURLExpired) {
			response.Error(c, http.StatusGone, "URL_EXPIRED", "URL has expired")
			return
		}
		response.NotFound(c, "URL not found")
		return
	}

	h.urlService.TrackClick(service.ClickRecord{
		URLID:     url.ID,
		IPAddress: c.ClientIP(),
		UserAgent: c.GetHeader("User-Agent"),
	})

	c.Redirect(http.StatusMovedPermanently, url.OriginalURL)
}

// DeleteURL godoc
// @Summary Delete a URL
// @Description Soft delete a URL (only owner can delete)
// @Tags urls
// @Produce json
// @Security BearerAuth
// @Param id path string true "URL ID"
// @Success 204 {string} string "No content"
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Router /api/urls/{id} [delete]
func (h *URLHandler) DeleteURL(c *gin.Context) {
	userID := c.MustGet("user_id").(uuid.UUID)

	urlIDStr := c.Param("id")
	urlID, err := uuid.Parse(urlIDStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_ID", "invalid URL ID")
		return
	}

	err = h.urlService.DeleteURL(c.Request.Context(), userID, urlID)
	if err != nil {
		if errors.Is(err, service.ErrURLNotOwned) {
			response.Forbidden(c, "access denied")
			return
		}
		if errors.Is(err, service.ErrURLNotFound) {
			response.NotFound(c, "URL not found")
			return
		}
		response.InternalError(c, "failed to delete URL")
		return
	}

	response.NoContent(c)
}

// GetStats godoc
// @Summary Get URL statistics
// @Description Get click statistics for a URL (only owner can view)
// @Tags urls
// @Produce json
// @Security BearerAuth
// @Param id path string true "URL ID"
// @Success 200 {object} response.APIResponse{data=models.URLStatsResponse}
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Router /api/urls/stats/{id} [get]
func (h *URLHandler) GetStats(c *gin.Context) {
	userID := c.MustGet("user_id").(uuid.UUID)

	urlIDStr := c.Param("id")
	urlID, err := uuid.Parse(urlIDStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_ID", "invalid URL ID")
		return
	}

	stats, err := h.urlService.GetURLStats(c.Request.Context(), userID, urlID)
	if err != nil {
		if errors.Is(err, service.ErrURLNotOwned) {
			response.Forbidden(c, "access denied")
			return
		}
		if errors.Is(err, service.ErrURLNotFound) {
			response.NotFound(c, "URL not found")
			return
		}
		response.InternalError(c, "failed to get stats")
		return
	}

	response.Success(c, http.StatusOK, stats)
}
