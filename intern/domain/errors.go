package domain

import "errors"

var (
	ErrTooLongName       = errors.New("the name you applied is too long")
	ErrAlreadyExists     = errors.New("already exists")
	ErrInvalidID         = errors.New("failed to validate id")
	ErrNoName            = errors.New("failed to fetch name")
	ErrNotFound          = errors.New("nothing was found")
	ErrFolderNameTooLong = errors.New("too long folder name")
)
