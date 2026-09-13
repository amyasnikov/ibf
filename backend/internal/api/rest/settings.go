package rest

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/service/auth"
)

type SettingsResponse = auth.SettingsDTO

type SettingsController struct {
	svc settingsService
}

func NewSettingsController(svc settingsService) *SettingsController {
	return &SettingsController{svc: svc}
}

// get returns application settings with secrets redacted.
//
// @Summary Get settings
// @Tags settings
// @Produce json
// @Success 200 {object} SettingsResponse
// @Failure default {object} ApiError
// @Router /settings [get]
func (ctrl *SettingsController) get(r gin.IRouter) {
	r.GET("/settings", handler(func(c *gin.Context, caller user.User) error {
		result, err := ctrl.svc.Get(c.Request.Context(), caller)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, result)
		return nil
	}))
}

// update recursively merges supplied settings and validates the resulting configuration.
//
// @Summary Update settings
// @Tags settings
// @Accept json
// @Produce json
// @Param request body auth.SettingsUpdateRequest true "Partial application settings"
// @Success 200 {object} MessageResponse
// @Failure default {object} ApiError
// @Router /settings [patch]
func (ctrl *SettingsController) update(r gin.IRouter) {
	r.PATCH("/settings", handler(func(c *gin.Context, caller user.User) error {
		var settings auth.SettingsUpdateRequest
		if err := c.ShouldBindJSON(&settings); err != nil {
			return err
		}
		err := ctrl.svc.Update(c.Request.Context(), caller, settings)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, MessageResponse{Message: "settings updated"})
		return nil
	}))
}

func (ctrl *SettingsController) Register(r gin.IRouter) {
	ctrl.get(r)
	ctrl.update(r)
}
