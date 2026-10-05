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
		if authHeader := c.GetHeader("Authorization"); strings.HasPrefix(authHeader, "Bearer ") {
			token := strings.TrimPrefix(authHeader, "Bearer ")
			u, err := authSvc.AuthenticateToken(c.Request.Context(), token)
			if err != nil {
				apiErr := NewApiError(err)
				c.AbortWithStatusJSON(apiErr.Code, apiErr)
				return
			}
			ctx := user.ContextWithUser(c.Request.Context(), u)
			ctx = user.ContextWithAuthMethod(ctx, user.AuthMethodToken)
			c.Request = c.Request.WithContext(ctx)
			c.Next()
			return
		}
		sessionID, err := c.Cookie(sessionCookieName)
		if err != nil || sessionID == "" {
			apiErr := newError(meta.ErrorKindAuthentication, "authentication required", nil)
			c.AbortWithStatusJSON(apiErr.Code, apiErr)
			return
		}
		u, err := authSvc.AuthenticateSession(c.Request.Context(), sessionID)
		if err != nil {
			apiErr := NewApiError(err)
			c.AbortWithStatusJSON(apiErr.Code, apiErr)
			return
		}
		ctx := user.ContextWithUser(c.Request.Context(), u)
		ctx = user.ContextWithAuthMethod(ctx, user.AuthMethodSession)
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
		AllowHeaders:     []string{"Content-Type", "Content-Length", "Accept-Encoding"},
		AllowCredentials: true,
		MaxAge:           24 * time.Hour,
	})
}
