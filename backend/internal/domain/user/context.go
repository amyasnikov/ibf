package user

import "context"

type contextKey string

const (
	userContextKey       contextKey = "user"
	authMethodContextKey contextKey = "authMethod"
)

func ContextWithUser(ctx context.Context, u User) context.Context {
	return context.WithValue(ctx, userContextKey, u)
}

func UserFromContext(ctx context.Context) (User, bool) {
	u, ok := ctx.Value(userContextKey).(User)
	return u, ok
}

// AuthMethod identifies how a user authenticated.
type AuthMethod int

const (
	AuthMethodSession AuthMethod = iota
	AuthMethodToken
)

func ContextWithAuthMethod(ctx context.Context, m AuthMethod) context.Context {
	return context.WithValue(ctx, authMethodContextKey, m)
}

func AuthMethodFromContext(ctx context.Context) AuthMethod {
	if m, ok := ctx.Value(authMethodContextKey).(AuthMethod); ok {
		return m
	}
	return AuthMethodSession
}
