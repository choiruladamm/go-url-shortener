package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net/url"
	"time"

	"github.com/choiruladamm/url-shortener/internal/models"
	"github.com/choiruladamm/url-shortener/internal/repository"
	"github.com/google/uuid"
)

const (
	shortCodeCharset  = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	defaultCodeLength = 7
	maxRetries        = 3
)

var (
	ErrInvalidURL  = errors.New("invalid URL format")
	ErrInvalidCode = errors.New("invalid short code")
	ErrCodeExists  = errors.New("short code already exists")
	ErrURLNotOwned = errors.New("URL not owned by user")
	ErrURLExpired  = errors.New("URL has expired")
	ErrURLNotFound   = errors.New("URL not found")
)

// ClickRecord for async click tracking
type ClickRecord struct {
	URLID     uuid.UUID
	IPAddress string
	UserAgent string
}

type URLService struct {
	urlRepo   repository.URLRepository
	clickChan chan ClickRecord
}

func NewURLService(urlRepo repository.URLRepository) *URLService {
	svc := &URLService{
		urlRepo:   urlRepo,
		clickChan: make(chan ClickRecord, 1000),
	}
	go svc.processClicks(context.Background())
	return svc
}

func (s *URLService) processClicks(ctx context.Context) {
	for {
		select {
		case click := <-s.clickChan:
			clickModel := &models.Click{
				URLID:     click.URLID,
				IPAddress: click.IPAddress,
				UserAgent: click.UserAgent,
			}
			if err := s.urlRepo.RecordClick(ctx, clickModel); err != nil {
				fmt.Printf("Failed to record click: %v\n", err)
			}
			s.urlRepo.IncrementClickCount(ctx, click.URLID)
		case <-ctx.Done():
			return
		}
	}
}

func (s *URLService) TrackClick(click ClickRecord) {
	select {
	case s.clickChan <- click:
	default:
		fmt.Printf("Click channel full, dropping click for URL %s\n", click.URLID)
	}
}

func (s *URLService) CreateURL(ctx context.Context, userID uuid.UUID, req *models.CreateURLRequest) (*models.URLResponse, error) {
	// Validate URL format
	parsedURL, err := url.Parse(req.OriginalURL)
	if err != nil || parsedURL.Scheme == "" || parsedURL.Host == "" {
		return nil, ErrInvalidURL
	}

	var shortCode string
	if req.CustomCode != "" {
		shortCode = req.CustomCode
	} else {
		shortCode, err = s.generateShortCode(ctx)
		if err != nil {
			return nil, err
		}
	}

	urlModel := &models.URL{
		UserID:      userID,
		OriginalURL: req.OriginalURL,
		ShortCode:   shortCode,
	}

	// Parse expires_at if provided
	if req.ExpiresAt != nil {
		t, err := time.Parse(time.RFC3339, *req.ExpiresAt)
		if err == nil {
			urlModel.ExpiresAt.Time = t
			urlModel.ExpiresAt.Valid = true
		}
	}

	err = s.urlRepo.Create(ctx, urlModel)
	if err != nil {
		if errors.Is(err, repository.ErrShortCodeExists) {
			if req.CustomCode != "" {
				return nil, ErrCodeExists
			}
			// Retry with new code
			for i := 0; i < maxRetries; i++ {
				shortCode, _ = s.generateShortCode(ctx)
				urlModel.ShortCode = shortCode
				err = s.urlRepo.Create(ctx, urlModel)
				if err == nil {
					break
				}
			}
			if err != nil {
				return nil, fmt.Errorf("failed to generate unique code: %w", err)
			}
		} else {
			return nil, fmt.Errorf("create URL: %w", err)
		}
	}

	return urlModel.ToResponse(), nil
}

func (s *URLService) generateShortCode(ctx context.Context) (string, error) {
	for i := 0; i < maxRetries; i++ {
		code, err := generateRandomString(defaultCodeLength)
		if err != nil {
			continue
		}

		_, err = s.urlRepo.FindByShortCode(ctx, code)
		if errors.Is(err, repository.ErrURLNotFound) {
			return code, nil
		}
	}

	return "", errors.New("failed to generate unique code")
}

func generateRandomString(length int) (string, error) {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	for i, b := range bytes {
		bytes[i] = shortCodeCharset[int(b)%len(shortCodeCharset)]
	}

	return string(bytes), nil
}

func (s *URLService) GetURLByCode(ctx context.Context, code string) (*models.URL, error) {
	urlModel, err := s.urlRepo.FindByShortCode(ctx, code)
	if err != nil {
		return nil, err
	}

	if urlModel.ExpiresAt.Valid && urlModel.ExpiresAt.Time.Before(time.Now()) {
		return nil, ErrURLExpired
	}

	return urlModel, nil
}

func (s *URLService) GetUserURLs(ctx context.Context, userID uuid.UUID) (*models.URLListResponse, error) {
	urls, err := s.urlRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("find user URLs: %w", err)
	}

	return &models.URLListResponse{
		URLs:  models.ToResponses(urls),
		Total: len(urls),
	}, nil
}

func (s *URLService) DeleteURL(ctx context.Context, userID, urlID uuid.UUID) error {
	urlModel, err := s.urlRepo.FindByID(ctx, urlID)
	if err != nil {
		return err
	}

	if urlModel.UserID != userID {
		return ErrURLNotOwned
	}

	return s.urlRepo.Delete(ctx, urlID)
}

// GetURLStats retrieves click statistics for a URL (only owner)
func (s *URLService) GetURLStats(ctx context.Context, userID, urlID uuid.UUID) (*models.URLStatsResponse, error) {
	// Check ownership
	urlModel, err := s.urlRepo.FindByID(ctx, urlID)
	if err != nil {
		return nil, err
	}

	if urlModel.UserID != userID {
		return nil, ErrURLNotOwned
	}

	// Get stats
	stats, err := s.urlRepo.GetClickStats(ctx, urlID, 100)
	if err != nil {
		return nil, fmt.Errorf("get click stats: %w", err)
	}

	// Convert clicks to DTO
	recentClicks := make([]models.ClickInfo, len(stats.RecentClicks))
	for i, click := range stats.RecentClicks {
		recentClicks[i] = models.ClickInfo{
			ClickedAt: click.ClickedAt,
			IPAddress: click.IPAddress,
			UserAgent: click.UserAgent,
		}
	}

	return &models.URLStatsResponse{
		URLID:        stats.URLID,
		ShortCode:    stats.ShortCode,
		TotalClicks:  stats.TotalClicks,
		RecentClicks: recentClicks,
	}, nil
}
