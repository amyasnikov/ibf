package rest

import (
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
)

const sessionCookieName = "session_id"

func AuthMiddleware(authSvc authService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var u user.User
		var err error
		if headers, present := c.Request.Header["Authorization"]; present {
			if len(headers) != 1 {
				err = meta.NewAuthenticationError("invalid authorization header")
			} else if parts := strings.Fields(headers[0]); len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
				err = meta.NewAuthenticationError("invalid authorization header")
			} else {
				u, err = authSvc.AuthenticateToken(c.Request.Context(), parts[1])
			}
		} else {
			var sessionID string
			sessionID, err = c.Cookie(sessionCookieName)
			if err != nil || sessionID == "" {
				err = meta.NewAuthenticationError("authentication required")
			} else {
				u, err = authSvc.AuthenticateSession(c.Request.Context(), sessionID)
			}
		}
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

func MockAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		mockUser := user.User{
			ID:          1,
			Username:    "mock",
			Email:       "mock@example.com",
			IsSuperuser: true,
			AuthMethod:  user.AuthMethodSession,
		}
		ctx := user.ContextWithUser(c.Request.Context(), mockUser)
		c.Request = c.Request.WithContext(ctx)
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
