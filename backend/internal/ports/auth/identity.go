package auth

import (
	"context"
	"errors"
)

var ErrUserNotFound = errors.New("user not found")
var ErrAuthRejected = errors.New("user auth rejected")

type Identity struct {
	Username string
	Email    string
	Groups   []string
}

type IdentityProvider interface {
	AuthenticatePassword(ctx context.Context, username, password string) (Identity, error)
	GetName() string
}
