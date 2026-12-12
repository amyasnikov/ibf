package rest

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/amyasnikov/ibf/internal/domain/user"
	"github.com/amyasnikov/ibf/internal/service/provider"
)

type ProviderSyncController struct {
	svc providerSyncService
}

func NewProviderSyncController(svc providerSyncService) *ProviderSyncController {
	return &ProviderSyncController{svc: svc}
}

func (ctrl *ProviderSyncController) Register(r ProtectedRoutes) {
	ctrl.get(r.Default)
	ctrl.patch(r.Default)
	ctrl.schedule(r.Workflows)
}

// @Summary Read provider sync configuration
// @Tags providers
// @Produce json
// @Param id path int true "Infra ID"
// @Success 200 {object} provider.SyncConfig
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /infras/{id}/providersync [get]
func (ctrl *ProviderSyncController) get(r gin.IRouter) {
	r.GET("/infras/:id/providersync", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		config, err := ctrl.svc.GetConfig(c.Request.Context(), caller, id)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, config)
		return nil
	}))
}

// @Summary Update provider sync configuration
// @Tags providers
// @Accept json
// @Produce json
// @Param id path int true "Infra ID"
// @Param request body provider.SyncConfigUpdate true "Provider sync configuration changes"
// @Success 200 {object} MessageResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /infras/{id}/providersync [patch]
func (ctrl *ProviderSyncController) patch(r gin.IRouter) {
	r.PATCH("/infras/:id/providersync", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		var request provider.SyncConfigUpdate
		if err := c.ShouldBindJSON(&request); err != nil {
			return err
		}
		if err := ctrl.svc.UpdateConfig(c.Request.Context(), caller, id, request); err != nil {
			return err
		}
		c.JSON(http.StatusOK, MessageResponse{Message: "provider sync configuration updated"})
		return nil
	}))
}

// @Summary Schedule provider sync
// @Tags providers
// @Accept json
// @Produce json
// @Param id path int true "Infra ID"
// @Param request body provider.SyncRequest false "Provider types to sync"
// @Success 200 {object} JobResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /infras/{id}/providersync [post]
func (ctrl *ProviderSyncController) schedule(r gin.IRouter) {
	r.POST("/infras/:id/providersync", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		var request provider.SyncRequest
		if err := bindOptionalJSON(c, &request); err != nil {
			return err
		}
		jb, err := ctrl.svc.Schedule(c.Request.Context(), caller, id, request)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, jb)
		return nil
	}))
}
