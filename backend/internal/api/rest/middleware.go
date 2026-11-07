package rest

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	mapset "github.com/deckarep/golang-set/v2"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
)

const sessionCookieName = "session_id"

func AuthMiddleware(authSvc authService) gin.HandlerFunc {
	return func(c *gin.Context) {
		u, err := authenticateRequest(c, authSvc)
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

func authenticateRequest(c *gin.Context, authSvc authService) (user.User, error) {
	if headers, present := c.Request.Header["Authorization"]; present {
		if len(headers) != 1 {
			return user.User{}, meta.NewAuthenticationError("invalid authorization header")
		}
		parts := strings.Fields(headers[0])
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			return user.User{}, meta.NewAuthenticationError("invalid authorization header")
		}
		return authSvc.AuthenticateToken(c.Request.Context(), parts[1])
	} else {
		var sessionID string
		sessionID, err := c.Cookie(sessionCookieName)
		if err != nil || sessionID == "" {
			return user.User{}, meta.NewAuthenticationError("authentication required")
		}
		return authSvc.AuthenticateSession(c.Request.Context(), sessionID)
	}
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
		if !ok || !mutatingMethods.Contains(c.Request.Method) || caller.Allows(grant) {
			c.Next()
			return
		}
		err := NewApiError(meta.NewAuthorizationError(fmt.Sprintf("API token does not allow %s operations", grant)))
		c.AbortWithStatusJSON(err.Code, err)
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
