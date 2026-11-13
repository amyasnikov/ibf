package user

import (
	"fmt"
	"regexp"

	"golang.org/x/crypto/bcrypt"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"
)

var emailRegexp = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

const bcryptCost = bcrypt.DefaultCost

type IdentitySource string

var (
	IdentitySourceLocal IdentitySource = "local"
	IdentitySourceLDAP  IdentitySource = "ldap"
)

// AuthMethod is how the current request authenticated the user.
type AuthMethod string

const (
	AuthMethodSession AuthMethod = "session"
	AuthMethodToken   AuthMethod = "token"
)

type User struct {
	ID             int64
	Username       string
	Email          string
	PasswordHash   string
	IsSuperuser    bool
	IdentitySource IdentitySource
	AuthMethod     AuthMethod  // set by request authentication; empty for internal callers
	TokenGrants    TokenGrants // effective only with AuthMethodToken
}

func (u User) GetName() string { return u.Username }

func (u User) IsTokenAuth() bool { return u.AuthMethod == AuthMethodToken }

// Allows reports whether the request credential permits the grant. Only API tokens are limited.
func (u User) Allows(grant Grant) bool {
	return !u.IsTokenAuth() || u.TokenGrants.Allows(grant)
}

// RequireGrant returns an authorization error when the request credential does not permit the grant.
func (u User) RequireGrant(grant Grant) error {
	if !u.Allows(grant) {
		return meta.NewAuthorizationError(fmt.Sprintf("API token does not allow %s operations", grant))
	}
	return nil
}

// HasLimitedToken reports whether the request uses an API token that lacks any grant.
func (u User) HasLimitedToken() bool {
	return u.IsTokenAuth() && !u.TokenGrants.IsFull()
}

func (u User) AsLink() meta.Link {
	if u.ID == 0 {
		return meta.EmptyLink
	}
	return meta.Link{ID: u.ID, Name: u.Username}
}

func (u *User) Validate() error {
	errs := meta.NewEntityValidationError("User")
	errs.AddError(meta.ValidateFieldLength("username", u.Username, 1, 255))
	errs.AddError(meta.ValidateFieldLength("email", u.Email, 0, 255))
	if u.Email != "" && !emailRegexp.MatchString(u.Email) {
		errs.AddError(meta.NewFieldError("email", "invalid email format"))
	}
	return errs.Err()
}

func (u *User) SetPassword(plain string) error {
	if len(plain) < 8 {
		return meta.NewEntityValErrorField("User", "password", "must be at least 8 characters")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(plain), bcryptCost)
	if err != nil {
		return err
	}
	u.PasswordHash = string(hash)
	return nil
}

func (u *User) CheckPassword(plain string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(plain))
	return err == nil
}
