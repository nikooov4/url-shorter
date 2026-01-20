package postgres

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"url-shorter/internal/repository"

	"github.com/jackc/pgx/v5/pgconn"
)

type URLRepo struct {
	db *sql.DB
}

func NewURLRepo(db *sql.DB) *URLRepo {
	return &URLRepo{db: db}
}

func (r *URLRepo) Create(ctx context.Context, userID int64, originalURL, shortKey string) (repository.URL, error) {
	if userID <= 0 {
		return repository.URL{}, errors.New("userID must be > 0")
	}

	originalURL = strings.TrimSpace(originalURL)
	shortKey = strings.TrimSpace(shortKey)

	if originalURL == "" {
		return repository.URL{}, errors.New("originalURL is empty")
	}
	if shortKey == "" {
		return repository.URL{}, errors.New("shortKey is empty")
	}

	const q = `
INSERT INTO urls (user_id, original_url, short_key)
VALUES ($1, $2, $3)
RETURNING id, user_id, original_url, short_key, created_at
`

	var u repository.URL
	err := r.db.QueryRowContext(ctx, q, userID, originalURL, shortKey).
		Scan(&u.ID, &u.UserID, &u.OriginalURL, &u.ShortKey, &u.CreatedAt)
	if err == nil {
		return u, nil
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23503": // foreign_key_violation
			return repository.URL{}, repository.ErrNotFound
		case "23505": // unique_violation
			return repository.URL{}, repository.ErrShortKeyExists
		}
		return repository.URL{}, err
	}

	return repository.URL{}, err
}

func (r *URLRepo) GetByShortKey(ctx context.Context, shortKey string) (repository.URL, error) {
	shortKey = strings.TrimSpace(shortKey)
	if shortKey == "" {
		return repository.URL{}, errors.New("shortKey is empty")
	}

	const q = `
SELECT id, user_id, original_url, short_key, created_at
FROM urls
WHERE short_key = $1
`

	var u repository.URL
	err := r.db.QueryRowContext(ctx, q, shortKey).
		Scan(&u.ID, &u.UserID, &u.OriginalURL, &u.ShortKey, &u.CreatedAt)
	if err == nil {
		return u, nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return repository.URL{}, repository.ErrNotFound
	}
	return repository.URL{}, err
}
