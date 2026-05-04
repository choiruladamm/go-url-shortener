package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/choiruladamm/url-shortener/internal/models"
	"github.com/google/uuid"
)

var ErrURLNotFound = errors.New("url not found")
var ErrShortCodeExists = errors.New("short code already exists")

type URLRepository interface {
	Create(ctx context.Context, url *models.URL) error
	FindByShortCode(ctx context.Context, shortCode string) (*models.URL, error)
	FindByID(ctx context.Context, id uuid.UUID) (*models.URL, error)
	FindByUserID(ctx context.Context, userID uuid.UUID) ([]*models.URL, error)
	Update(ctx context.Context, url *models.URL) error
	Delete(ctx context.Context, id uuid.UUID) error
	IncrementClickCount(ctx context.Context, id uuid.UUID) error
	RecordClick(ctx context.Context, click *models.Click) error
	GetClickStats(ctx context.Context, urlID uuid.UUID, limit int) (*models.ClickStats, error)
}

type urlRepository struct {
	db *sql.DB
}

func NewURLRepository(db *sql.DB) URLRepository {
	return &urlRepository{db: db}
}

func (r *urlRepository) Create(ctx context.Context, url *models.URL) error {
	query := `
		INSERT INTO urls (user_id, original_url, short_code, expires_at, created_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at
	`

	var expiresAt sql.NullTime
	if url.ExpiresAt.Valid {
		expiresAt = url.ExpiresAt
	}

	err := r.db.QueryRowContext(
		ctx,
		query,
		url.UserID,
		url.OriginalURL,
		url.ShortCode,
		expiresAt,
		time.Now(),
	).Scan(&url.ID, &url.CreatedAt)

	if err != nil {
		if isUniqueViolation(err) {
			return ErrShortCodeExists
		}
		return err
	}

	return nil
}

func (r *urlRepository) FindByShortCode(ctx context.Context, shortCode string) (*models.URL, error) {
	query := `
		SELECT id, user_id, original_url, short_code, expires_at, click_count, is_deleted, created_at
		FROM urls
		WHERE short_code = $1 AND is_deleted = FALSE
	`

	url := &models.URL{}
	err := r.db.QueryRowContext(ctx, query, shortCode).Scan(
		&url.ID,
		&url.UserID,
		&url.OriginalURL,
		&url.ShortCode,
		&url.ExpiresAt,
		&url.ClickCount,
		&url.IsDeleted,
		&url.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrURLNotFound
		}
		return nil, err
	}

	return url, nil
}

func (r *urlRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.URL, error) {
	query := `
		SELECT id, user_id, original_url, short_code, expires_at, click_count, is_deleted, created_at
		FROM urls
		WHERE id = $1 AND is_deleted = FALSE
	`

	url := &models.URL{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&url.ID,
		&url.UserID,
		&url.OriginalURL,
		&url.ShortCode,
		&url.ExpiresAt,
		&url.ClickCount,
		&url.IsDeleted,
		&url.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrURLNotFound
		}
		return nil, err
	}

	return url, nil
}

func (r *urlRepository) FindByUserID(ctx context.Context, userID uuid.UUID) ([]*models.URL, error) {
	query := `
		SELECT id, user_id, original_url, short_code, expires_at, click_count, is_deleted, created_at
		FROM urls
		WHERE user_id = $1 AND is_deleted = FALSE
		ORDER BY created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var urls []*models.URL
	for rows.Next() {
		url := &models.URL{}
		err := rows.Scan(
			&url.ID,
			&url.UserID,
			&url.OriginalURL,
			&url.ShortCode,
			&url.ExpiresAt,
			&url.ClickCount,
			&url.IsDeleted,
			&url.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		urls = append(urls, url)
	}

	return urls, rows.Err()
}

func (r *urlRepository) Update(ctx context.Context, url *models.URL) error {
	query := `
		UPDATE urls
		SET original_url = $1, expires_at = $2
		WHERE id = $3 AND is_deleted = FALSE
	`

	var expiresAt sql.NullTime
	if url.ExpiresAt.Valid {
		expiresAt = url.ExpiresAt
	}

	result, err := r.db.ExecContext(ctx, query, url.OriginalURL, expiresAt, url.ID)
	if err != nil {
		return err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return ErrURLNotFound
	}

	return nil
}

func (r *urlRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE urls SET is_deleted = TRUE WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return ErrURLNotFound
	}

	return nil
}

func (r *urlRepository) IncrementClickCount(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE urls SET click_count = click_count + 1 WHERE id = $1 AND is_deleted = FALSE`

	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

func (r *urlRepository) RecordClick(ctx context.Context, click *models.Click) error {
	query := `
		INSERT INTO clicks (url_id, clicked_at, ip_address, user_agent)
		VALUES ($1, $2, $3, $4)
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		click.URLID,
		time.Now(),
		click.IPAddress,
		click.UserAgent,
	)
	return err
}

func (r *urlRepository) GetClickStats(ctx context.Context, urlID uuid.UUID, limit int) (*models.ClickStats, error) {
	// Get URL info
	url, err := r.FindByID(ctx, urlID)
	if err != nil {
		return nil, err
	}

	// Get recent clicks
	query := `
		SELECT id, url_id, clicked_at, ip_address, user_agent
		FROM clicks
		WHERE url_id = $1
		ORDER BY clicked_at DESC
		LIMIT $2
	`

	rows, err := r.db.QueryContext(ctx, query, urlID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var clicks []models.Click
	for rows.Next() {
		click := models.Click{}
		err := rows.Scan(
			&click.ID,
			&click.URLID,
			&click.ClickedAt,
			&click.IPAddress,
			&click.UserAgent,
		)
		if err != nil {
			return nil, err
		}
		clicks = append(clicks, click)
	}

	return &models.ClickStats{
		URLID:       url.ID,
		ShortCode:   url.ShortCode,
		TotalClicks: url.ClickCount,
		RecentClicks: clicks,
	}, nil
}