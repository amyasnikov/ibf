package rest

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"

	domainsettings "github.com/amyasnikov/iacinator/internal/domain/settings"
	"github.com/amyasnikov/iacinator/internal/domain/user"
)

type SettingsController struct{ svc settingsService }
type SettingsResponse = domainsettings.Settings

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

// patch recursively updates application settings.
//
// @Summary Update settings
// @Tags settings
// @Accept json
// @Produce json
// @Param request body map[string]interface{} true "Settings patch"
// @Success 200 {object} SettingsResponse
// @Failure default {object} ApiError
// @Router /settings [patch]
func (ctrl *SettingsController) patch(r gin.IRouter) {
	r.PATCH("/settings", handler(func(c *gin.Context, caller user.User) error {
		var patch json.RawMessage
		if err := c.ShouldBindJSON(&patch); err != nil {
			return err
		}
		result, err := ctrl.svc.Patch(c.Request.Context(), caller, patch)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, result)
		return nil
	}))
}

func (ctrl *SettingsController) Register(r gin.IRouter) { ctrl.get(r); ctrl.patch(r) }
