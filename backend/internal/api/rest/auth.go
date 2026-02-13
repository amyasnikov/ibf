package rest

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/service/crudservice"
)

type AuthController struct {
	svc AuthService
}

func NewAuthController(svc AuthService) *AuthController {
	return &AuthController{svc: svc}
}

func (ctrl *AuthController) login(r gin.IRouter) {
	r.POST("/login", func(c *gin.Context) {
		var request crudservice.LoginRequest
		if err := c.BindJSON(&request); err != nil {
			handleError(c, err)
			return
		}
		sessionID, resp, err := ctrl.svc.Login(c.Request.Context(), request)
		if err != nil {
			handleError(c, err)
			return
		}
		setSessionCookie(c, sessionID, user.DefaultSessionTTL)
		c.JSON(http.StatusOK, resp)
	})
}

func (ctrl *AuthController) logout(r gin.IRouter) {
	r.POST("/logout", func(c *gin.Context) {
		sessionID, err := c.Cookie(sessionCookieName)
		if err != nil || sessionID == "" {
			c.JSON(http.StatusOK, gin.H{"message": "logged out"})
			return
		}
		_ = ctrl.svc.Logout(c.Request.Context(), sessionID)
		clearSessionCookie(c)
		c.JSON(http.StatusOK, gin.H{"message": "logged out"})
	})
}

func (ctrl *AuthController) Register(r gin.IRouter) {
	ctrl.login(r)
	ctrl.logout(r)
}
