package repository

import "errors"

var (
	ErrNotFound            = errors.New("repository entity not found")
	ErrApiTokenIDCollision = errors.New("API token ID collision")
)
