package postgres

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"url-shorter/internal/repository"

	"github.com/jackc/pgx/v5/pgconn"
)

type UserRepo struct {
	db *sql.DB
}

func NewUserRepo(db *sql.DB) *UserRepo {
	return &UserRepo{db: db}
}

func (r *UserRepo) Create(ctx context.Context, username string) (repository.User, error) {
	username = strings.TrimSpace(username)
	if username == "" {
		return repository.User{}, errors.New("username is empty")
	}

	const q = `INSERT INTO users (username) VALUES ($1) RETURNING id, username`

	var u repository.User
	err := r.db.QueryRowContext(ctx, q, username).Scan(&u.ID, &u.Username)
	if err == nil {
		return u, nil
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return repository.User{}, repository.ErrUserAlreadyExists
	}

	return repository.User{}, err
}

func (r *UserRepo) GetByUsername(ctx context.Context, username string) (repository.User, error) {
	const q = `SELECT id, username FROM users WHERE username = $1`

	var u repository.User
	err := r.db.QueryRowContext(ctx, q, username).Scan(&u.ID, &u.Username)
	if err == nil {
		return u, nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return repository.User{}, repository.ErrNotFound
	}
	return repository.User{}, err
}
