package repository

import "errors"

var (
	ErrNotFound    = errors.New("repository entity not found")
	ErrIDCollision = errors.New("ID collision")
)
