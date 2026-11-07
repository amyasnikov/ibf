package user

import (
	"testing"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"

	"github.com/stretchr/testify/assert"
)

type userOption func(*User)

func newValidUser(opts ...userOption) User {
	u := User{
		ID:       1,
		Username: "admin",
		Email:    "admin@example.com",
	}
	for _, opt := range opts {
		opt(&u)
	}
	return u
}

func withUsername(name string) userOption {
	return func(u *User) {
		u.Username = name
	}
}

func withEmail(email string) userOption {
	return func(u *User) {
		u.Email = email
	}
}

func TestUserValidate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		opts        []userOption
		wantErrText string
	}{
		{
			name:        "valid user",
			opts:        nil,
			wantErrText: "",
		},
		{
			name:        "empty username",
			opts:        []userOption{withUsername("")},
			wantErrText: "field is required",
		},
		{
			name:        "empty email",
			opts:        []userOption{withEmail("")},
			wantErrText: "", // empty email is allowed
		},
		{
			name:        "invalid email format",
			opts:        []userOption{withEmail("not-an-email")},
			wantErrText: "invalid email format",
		},
		{
			name:        "email without domain",
			opts:        []userOption{withEmail("user@")},
			wantErrText: "invalid email format",
		},
		{
			name:        "email with subdomain",
			opts:        []userOption{withEmail("user@sub.example.com")},
			wantErrText: "",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			u := newValidUser(test.opts...)
			err := u.Validate()
			if test.wantErrText == "" {
				assert.NoError(t, err)
				return
			}
			meta.AssertValidationErrorContains(t, err, test.wantErrText)
		})
	}
}

func TestUserSetPassword(t *testing.T) {
	t.Parallel()

	t.Run("valid password", func(t *testing.T) {
		t.Parallel()

		u := newValidUser()
		err := u.SetPassword("securepassword123")
		assert.NoError(t, err)
		assert.NotEmpty(t, u.PasswordHash)
		assert.NotEqual(t, "securepassword123", u.PasswordHash)
	})

	t.Run("short password", func(t *testing.T) {
		t.Parallel()

		u := newValidUser()
		err := u.SetPassword("short")
		meta.AssertValidationErrorContains(t, err, "must be at least 8 characters")
	})
}

func TestUserCheckPassword(t *testing.T) {
	t.Parallel()

	u := newValidUser()
	err := u.SetPassword("securepassword123")
	assert.NoError(t, err)

	assert.True(t, u.CheckPassword("securepassword123"))
	assert.False(t, u.CheckPassword("wrongpassword"))
	assert.False(t, u.CheckPassword(""))
}

func TestUserTokenRestrictions(t *testing.T) {
	writeOnly := TokenGrants{Write: true}
	full := TokenGrants{Write: true, Workflows: true, Apply: true}
	for _, tc := range []struct {
		name        string
		user        User
		tokenAuth   bool
		allowsApply bool
		limited     bool
	}{
		{name: "internal caller", user: User{TokenGrants: writeOnly}, allowsApply: true},
		{name: "session", user: User{AuthMethod: AuthMethodSession}, allowsApply: true},
		{name: "limited token", user: User{AuthMethod: AuthMethodToken, TokenGrants: writeOnly}, tokenAuth: true, limited: true},
		{name: "full token", user: User{AuthMethod: AuthMethodToken, TokenGrants: full}, tokenAuth: true, allowsApply: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.tokenAuth, tc.user.IsTokenAuth())
			assert.True(t, tc.user.Allows(GrantWrite))
			assert.Equal(t, tc.allowsApply, tc.user.Allows(GrantApply))
			assert.Equal(t, tc.limited, tc.user.HasLimitedToken())
		})
	}
}
