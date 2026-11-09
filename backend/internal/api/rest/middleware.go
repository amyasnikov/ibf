package rest

import (
	"net/http"
	"strings"
	"time"

	mapset "github.com/deckarep/golang-set/v2"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/service/authz"
)

const sessionCookieName = "session_id"

func AuthMiddleware(authSvc authService) gin.HandlerFunc {
	return authenticateWith(func(c *gin.Context) (user.User, error) {
		if _, present := c.Request.Header["Authorization"]; present {
			return authenticateBearer(c, authSvc)
		}
		sessionID, err := c.Cookie(sessionCookieName)
		if err != nil || sessionID == "" {
			return user.User{}, meta.NewAuthenticationError("authentication required")
		}
		return authSvc.AuthenticateSession(c.Request.Context(), sessionID)
	})
}

// BearerAuthMiddleware authenticates requests by API token only; session cookies are ignored.
func BearerAuthMiddleware(authSvc bearerAuthenticator) gin.HandlerFunc {
	return authenticateWith(func(c *gin.Context) (user.User, error) {
		return authenticateBearer(c, authSvc)
	})
}

func authenticateWith(authenticate func(*gin.Context) (user.User, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		u, err := authenticate(c)
		if err != nil {
			apiErr := NewApiError(err)
			c.AbortWithStatusJSON(apiErr.Code, apiErr)
			return
		}
		ctx := user.ContextWithUser(c.Request.Context(), u)
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}

func authenticateBearer(c *gin.Context, authSvc bearerAuthenticator) (user.User, error) {
	headers := c.Request.Header["Authorization"]
	if len(headers) == 0 {
		return user.User{}, meta.NewAuthenticationError("authentication required")
	}
	if len(headers) != 1 {
		return user.User{}, meta.NewAuthenticationError("invalid authorization header")
	}
	parts := strings.Fields(headers[0])
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return user.User{}, meta.NewAuthenticationError("invalid authorization header")
	}
	return authSvc.AuthenticateToken(c.Request.Context(), parts[1])
}

func MockAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		mockUser := user.User{
			ID:          1,
			Username:    "mock",
			Email:       "mock@example.com",
			IsSuperuser: true,
		}
		ctx := user.ContextWithUser(c.Request.Context(), mockUser)
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}

// RequireTokenGrant rejects mutating requests whose API token lacks the grant. Safe methods always pass.
func RequireTokenGrant(grant user.Grant) gin.HandlerFunc {
	mutatingMethods := mapset.NewSet(http.MethodPost, http.MethodPatch, http.MethodPut, http.MethodDelete)

	return func(c *gin.Context) {
		caller, ok := user.UserFromContext(c.Request.Context())
		if !ok || !mutatingMethods.Contains(c.Request.Method) {
			c.Next()
			return
		}
		if err := authz.RequireTokenGrant(caller, grant); err != nil {
			apiErr := NewApiError(err)
			c.AbortWithStatusJSON(apiErr.Code, apiErr)
			return
		}
		c.Next()
	}
}

func CORSMiddleware(allowedOrigins []string) gin.HandlerFunc {
	return cors.New(cors.Config{
		AllowOrigins:     allowedOrigins,
		AllowMethods:     []string{"GET", "POST", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Content-Type", "Content-Length", "Accept-Encoding", "Authorization"},
		AllowCredentials: true,
		MaxAge:           24 * time.Hour,
	})
}
