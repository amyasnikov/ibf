package rest

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/amyasnikov/ibf/internal/api/rest/queryparams"
	"github.com/amyasnikov/ibf/internal/domain/user"
	"github.com/amyasnikov/ibf/internal/service/provider"
)

type ProviderTypeController struct {
	svc providerTypeService
}

func NewProviderTypeController(svc providerTypeService) *ProviderTypeController {
	return &ProviderTypeController{svc: svc}
}

// list lists provider types.
//
// @Summary List provider types
// @Tags providertypes
// @Produce json
// @Param id path int true "Infra ID"
// @Param id query int false "Provider type ID"
// @Param page query int false "Page number"
// @Param size query int false "Page size"
// @Param q query string false "Search query"
// @Param sort query string false "Sort field"
// @Param name query string false "Name filter"
// @Success 200 {object} ProviderTypeListResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /infras/{id}/providertypes [get]
func (ctrl *ProviderTypeController) list(r gin.IRouter) {
	r.GET("/infras/:id/providertypes", handlerWithId(func(c *gin.Context, caller user.User, infraID int64) error {
		qset := extractQSet(c, caller, &queryparams.ProviderTypeQSet{})
		items, err := ctrl.svc.List(c.Request.Context(), caller, infraID, qset)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, items)
		return nil
	}))
}

// getByID gets a provider type.
//
// @Summary Get provider type
// @Tags providertypes
// @Produce json
// @Param id path int true "Provider type ID"
// @Success 200 {object} provider.ProviderType
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /providertypes/{id} [get]
func (ctrl *ProviderTypeController) getByID(r gin.IRouter) {
	r.GET("/providertypes/:id", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		item, err := ctrl.svc.GetByID(c.Request.Context(), caller, id)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, item)
		return nil
	}))
}

// create creates a provider type.
//
// @Summary Create provider type
// @Tags providertypes
// @Accept json
// @Produce json
// @Param id path int true "Infra ID"
// @Param request body provider.ProviderTypeCreateRequest true "Provider type"
// @Success 201 {object} provider.ProviderTypeCreateResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /infras/{id}/providertypes [post]
func (ctrl *ProviderTypeController) create(r gin.IRouter) {
	r.POST("/infras/:id/providertypes", handlerWithId(func(c *gin.Context, caller user.User, infraID int64) error {
		var request provider.ProviderTypeCreateRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			return err
		}
		item, err := ctrl.svc.Create(c.Request.Context(), caller, infraID, request)
		if err != nil {
			return err
		}
		c.JSON(http.StatusCreated, item)
		return nil
	}))
}

// update updates a provider type.
//
// @Summary Update provider type
// @Tags providertypes
// @Accept json
// @Produce json
// @Param id path int true "Provider type ID"
// @Param request body provider.ProviderTypeUpdateRequest true "Provider type patch"
// @Success 200 {object} MessageResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /providertypes/{id} [patch]
func (ctrl *ProviderTypeController) update(r gin.IRouter) {
	r.PATCH("/providertypes/:id", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		var request provider.ProviderTypeUpdateRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			return err
		}
		if err := ctrl.svc.Update(c.Request.Context(), caller, id, request); err != nil {
			return err
		}
		c.JSON(http.StatusOK, MessageResponse{Message: "provider type updated"})
		return nil
	}))
}

// delete deletes a provider type.
//
// @Summary Delete provider type
// @Tags providertypes
// @Param id path int true "Provider type ID"
// @Success 204
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /providertypes/{id} [delete]
func (ctrl *ProviderTypeController) delete(r gin.IRouter) {
	r.DELETE("/providertypes/:id", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		if err := ctrl.svc.Delete(c.Request.Context(), caller, id); err != nil {
			return err
		}
		c.Status(http.StatusNoContent)
		return nil
	}))
}

// deletePreview previews provider type deletion.
//
// @Summary Preview provider type deletion
// @Tags providertypes
// @Produce json
// @Param id path int true "Provider type ID"
// @Success 200 {object} DeletePreviewResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /providertypes/{id}/delete-preview [get]
func (ctrl *ProviderTypeController) deletePreview(r gin.IRouter) {
	r.GET("/providertypes/:id/delete-preview", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		preview, err := ctrl.svc.DeletePreview(c.Request.Context(), caller, id)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, preview)
		return nil
	}))
}

// scheduleSchemaSync schedules provider schema sync.
//
// @Summary Schedule provider type schema sync
// @Tags providertypes
// @Produce json
// @Param id path int true "Provider type ID"
// @Success 200 {object} JobResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /providertypes/{id}/schemasync [post]
func (ctrl *ProviderTypeController) scheduleSchemaSync(r gin.IRouter) {
	r.POST("/providertypes/:id/schemasync", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		job, err := ctrl.svc.ScheduleSchemaSync(c.Request.Context(), caller, id)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, job)
		return nil
	}))
}

func (ctrl *ProviderTypeController) Register(r ProtectedRoutes) {
	ctrl.list(r.Default)
	ctrl.getByID(r.Default)
	ctrl.create(r.Default)
	ctrl.update(r.Default)
	ctrl.delete(r.Default)
	ctrl.deletePreview(r.Default)
	ctrl.scheduleSchemaSync(r.Workflows)
}
