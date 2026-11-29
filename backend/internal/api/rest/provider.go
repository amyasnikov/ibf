package rest

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/amyasnikov/ibf/internal/api/rest/queryparams"
	"github.com/amyasnikov/ibf/internal/domain/user"
	"github.com/amyasnikov/ibf/internal/service/provider"
)

type ProviderController struct {
	svc providerService
}

func NewProviderController(svc providerService) *ProviderController {
	return &ProviderController{svc: svc}
}

// list lists providers.
//
// @Summary List providers
// @Tags providers
// @Produce json
// @Param id path int true "Infra ID"
// @Param id query int false "Provider ID"
// @Param page query int false "Page number"
// @Param size query int false "Page size"
// @Param q query string false "Search query"
// @Param sort query string false "Sort field"
// @Param provider_type query int false "Provider type filter"
// @Param name query string false "Name filter"
// @Success 200 {object} ProviderListResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /infras/{id}/providers [get]
func (ctrl *ProviderController) list(r gin.IRouter) {
	r.GET("/infras/:id/providers", handlerWithId(func(c *gin.Context, caller user.User, infraID int64) error {
		qset := extractQSet(c, caller, &queryparams.ProviderQSet{})
		items, err := ctrl.svc.List(c.Request.Context(), caller, infraID, qset)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, items)
		return nil
	}))
}

// getByID gets a provider.
//
// @Summary Get provider
// @Tags providers
// @Produce json
// @Param id path int true "Provider ID"
// @Success 200 {object} provider.Provider
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /providers/{id} [get]
func (ctrl *ProviderController) getByID(r gin.IRouter) {
	r.GET("/providers/:id", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		item, err := ctrl.svc.GetByID(c.Request.Context(), caller, id)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, item)
		return nil
	}))
}

// create creates a provider.
//
// @Summary Create provider
// @Tags providers
// @Accept json
// @Produce json
// @Param id path int true "Infra ID"
// @Param request body provider.ProviderCreateRequest true "Provider"
// @Success 201 {object} provider.ProviderCreateResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /infras/{id}/providers [post]
func (ctrl *ProviderController) create(r gin.IRouter) {
	r.POST("/infras/:id/providers", handlerWithId(func(c *gin.Context, caller user.User, infraID int64) error {
		var request provider.ProviderCreateRequest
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

// update updates a provider.
//
// @Summary Update provider
// @Tags providers
// @Accept json
// @Produce json
// @Param id path int true "Provider ID"
// @Param request body provider.ProviderUpdateRequest true "Provider patch"
// @Success 200 {object} MessageResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /providers/{id} [patch]
func (ctrl *ProviderController) update(r gin.IRouter) {
	r.PATCH("/providers/:id", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		var request provider.ProviderUpdateRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			return err
		}
		if err := ctrl.svc.Update(c.Request.Context(), caller, id, request); err != nil {
			return err
		}
		c.JSON(http.StatusOK, MessageResponse{Message: "provider updated"})
		return nil
	}))
}

// delete deletes a provider.
//
// @Summary Delete provider
// @Tags providers
// @Param id path int true "Provider ID"
// @Success 204
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /providers/{id} [delete]
func (ctrl *ProviderController) delete(r gin.IRouter) {
	r.DELETE("/providers/:id", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		if err := ctrl.svc.Delete(c.Request.Context(), caller, id); err != nil {
			return err
		}
		c.Status(http.StatusNoContent)
		return nil
	}))
}

// deletePreview previews provider deletion.
//
// @Summary Preview provider deletion
// @Tags providers
// @Produce json
// @Param id path int true "Provider ID"
// @Success 200 {object} DeletePreviewResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /providers/{id}/delete-preview [get]
func (ctrl *ProviderController) deletePreview(r gin.IRouter) {
	r.GET("/providers/:id/delete-preview", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		preview, err := ctrl.svc.DeletePreview(c.Request.Context(), caller, id)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, preview)
		return nil
	}))
}

func (ctrl *ProviderController) Register(r ProtectedRoutes) {
	ctrl.list(r.Default)
	ctrl.getByID(r.Default)
	ctrl.create(r.Default)
	ctrl.update(r.Default)
	ctrl.delete(r.Default)
	ctrl.deletePreview(r.Default)
}
