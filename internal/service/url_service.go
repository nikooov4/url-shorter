package service

import (
	"context"
	"errors"
	"url-shorter/internal/repository"
)

type URLService struct {
	repo repository.URLRepository
	gen  KeyGenerator
}

type KeyGenerator interface {
	NewKey(ctx context.Context) (string, error)
}

func NewURLService(repo repository.URLRepository, gen KeyGenerator) *URLService {
	return &URLService{repo: repo, gen: gen}
}

func (s *URLService) Shorten(ctx context.Context, userID int64, originalURL string) (repository.URL, error) {
	const maxAttempts = 10

	for i := 0; i < maxAttempts; i++ {
		shortKey, err := s.gen.NewKey(ctx)
		if err != nil {
			return repository.URL{}, err
		}

		u, err := s.repo.Create(ctx, userID, originalURL, shortKey)
		if err == nil {
			return u, nil
		}

		if err == repository.ErrShortKeyExists {
			continue
		}

		return repository.URL{}, err
	}

	return repository.URL{}, errors.New("could not generate unique key")
}

func (s *URLService) Resolve(ctx context.Context, shortKey string) (repository.URL, error) {
	url, err := s.repo.GetByShortKey(ctx, shortKey)
	if err != nil {
		return repository.URL{}, err
	}
	return url, nil
}
