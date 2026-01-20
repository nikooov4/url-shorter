package repository

import (
	"context"
	"time"
)

type URL struct {
	ID          int64
	UserID      int64
	OriginalURL string
	ShortKey    string
	CreatedAt   time.Time
}

type URLRepository interface {
	Create(ctx context.Context, userID int64, originalURL, shortKey string) (URL, error)
	GetByShortKey(ctx context.Context, shortKey string) (URL, error)
}
