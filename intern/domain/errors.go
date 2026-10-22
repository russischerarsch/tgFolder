package domain

import "errors"

var (
	ErrTooLongName = errors.New("the name you applied is too long")
	ErrUserExists  = errors.New("user already exists")
	ErrInvalidID   = errors.New("failed to validate id")
	ErrNoName      = errors.New("failed to fetch name")
)
