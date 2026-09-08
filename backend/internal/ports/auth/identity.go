package auth

import (
	"context"
	"errors"

	"github.com/amyasnikov/iacinator/internal/domain/user"
)

var ErrUserNotFound = errors.New("user not found")
var ErrAuthRejected = errors.New("user auth rejected")

type ExternalGroup struct {
	ID   string
	Name string
}

type Identity struct {
	Source   user.IdentitySource
	Username string
	Email    string
	Groups   []ExternalGroup
}

type IdentityProvider interface {
	AuthenticatePassword(ctx context.Context, username, password string) (Identity, error)
	GetName() string
}
