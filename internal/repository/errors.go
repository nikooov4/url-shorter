package repository

import "errors"

var (
	ErrUserAlreadyExists = errors.New("user already exists")
	ErrShortKeyExists    = errors.New("short key already exists")
	ErrNotFound          = errors.New("not found")
)
