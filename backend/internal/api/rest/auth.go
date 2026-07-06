package rest

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/service/auth"
)

type AuthController struct {
	svc authService
}

func NewAuthController(svc authService) *AuthController {
	return &AuthController{svc: svc}
}

// login authenticates a user.
//
// @Summary Login
// @Tags auth
// @Accept json
// @Produce json
// @Param request body auth.LoginRequest true "Login credentials"
// @Success 200 {object} auth.LoginResponse
// @Failure default {object} ApiError
// @Router /login [post]
func (ctrl *AuthController) login(r gin.IRouter) {
	r.POST("/login", func(c *gin.Context) {
		var request auth.LoginRequest
		if err := c.ShouldBindJSON(&request); err != nil {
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

// logout clears the current session.
//
// @Summary Logout
// @Tags auth
// @Produce json
// @Success 200 {object} MessageResponse
// @Failure default {object} ApiError
// @Router /logout [post]
func (ctrl *AuthController) logout(r gin.IRouter) {
	r.POST("/logout", func(c *gin.Context) {
		sessionID, err := c.Cookie(sessionCookieName)
		if err != nil || sessionID == "" {
			c.JSON(http.StatusOK, MessageResponse{Message: "logged out"})
			return
		}
		_ = ctrl.svc.Logout(c.Request.Context(), sessionID)
		clearSessionCookie(c)
		c.JSON(http.StatusOK, MessageResponse{Message: "logged out"})
	})
}

func (ctrl *AuthController) Register(r gin.IRouter) {
	ctrl.login(r)
	ctrl.logout(r)
}
