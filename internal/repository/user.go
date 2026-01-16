package repository

import "context"

type User struct {
	ID       int64
	Username string
}

type UserRepository interface {
	Create(ctx context.Context, username string) (User, error)
	GetByUsername(ctx context.Context, username string) (User, error)
}
