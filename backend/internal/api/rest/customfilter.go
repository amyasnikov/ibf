package rest

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/amyasnikov/iacinator/internal/api/rest/queryparams"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/service/customfilter"
)

type CustomFilterController struct {
	svc *customfilter.Service
}

func NewCustomFilterController(svc *customfilter.Service) *CustomFilterController {
	return &CustomFilterController{svc: svc}
}

// list lists custom filters for a scope.
//
// @Summary List custom filters by scope
// @Tags customfilters
// @Produce json
// @Param id path int true "Scope ID"
// @Param page query int false "Page number"
// @Param size query int false "Page size"
// @Success 200 {object} CustomFilterListResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Router /scopes/{id}/customfilters [get]
func (ctrl *CustomFilterController) list(r gin.IRouter) {
	r.GET("/scopes/:id/customfilters", handlerWithId(func(c *gin.Context, caller user.User, scopeID int64) error {
		opts, err := extractOptions[*queryparams.CustomFilterQuery](c, caller)
		if err != nil {
			return err
		}
		items, err := ctrl.svc.List(c.Request.Context(), caller, scopeID, opts...)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, items)
		return nil
	}))
}

// getByID gets a custom filter.
//
// @Summary Get custom filter
// @Tags customfilters
// @Produce json
// @Param id path int true "Custom filter ID"
// @Success 200 {object} customfilter.CustomFilter
// @Failure default {object} ApiError
// @Security CookieAuth
// @Router /customfilters/{id} [get]
func (ctrl *CustomFilterController) getByID(r gin.IRouter) {
	r.GET("/customfilters/:id", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		item, err := ctrl.svc.GetByID(c.Request.Context(), caller, id)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, item)
		return nil
	}))
}

// create creates a custom filter.
//
// @Summary Create custom filter
// @Tags customfilters
// @Accept json
// @Produce json
// @Param id path int true "Scope ID"
// @Param request body customfilter.CreateRequest true "Custom filter"
// @Success 201 {object} customfilter.CreateResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Router /scopes/{id}/customfilters [post]
func (ctrl *CustomFilterController) create(r gin.IRouter) {
	r.POST("/scopes/:id/customfilters", handlerWithId(func(c *gin.Context, caller user.User, scopeID int64) error {
		var request customfilter.CreateRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			return err
		}
		item, err := ctrl.svc.Create(c.Request.Context(), caller, scopeID, request)
		if err != nil {
			return err
		}
		c.JSON(http.StatusCreated, item)
		return nil
	}))
}

// update updates a custom filter.
//
// @Summary Update custom filter
// @Tags customfilters
// @Accept json
// @Produce json
// @Param id path int true "Custom filter ID"
// @Param request body customfilter.UpdateRequest true "Custom filter patch"
// @Success 200 {object} MessageResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Router /customfilters/{id} [patch]
func (ctrl *CustomFilterController) update(r gin.IRouter) {
	r.PATCH("/customfilters/:id", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		var request customfilter.UpdateRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			return err
		}
		if err := ctrl.svc.Update(c.Request.Context(), caller, id, request); err != nil {
			return err
		}
		c.JSON(http.StatusOK, MessageResponse{Message: "custom filter updated"})
		return nil
	}))
}

// delete deletes a custom filter.
//
// @Summary Delete custom filter
// @Tags customfilters
// @Param id path int true "Custom filter ID"
// @Success 204
// @Failure default {object} ApiError
// @Security CookieAuth
// @Router /customfilters/{id} [delete]
func (ctrl *CustomFilterController) delete(r gin.IRouter) {
	r.DELETE("/customfilters/:id", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		if err := ctrl.svc.Delete(c.Request.Context(), caller, id); err != nil {
			return err
		}
		c.Status(http.StatusNoContent)
		return nil
	}))
}

// deletePreview previews custom-filter deletion.
//
// @Summary Preview custom-filter deletion
// @Tags customfilters
// @Produce json
// @Param id path int true "Custom filter ID"
// @Success 200 {object} DeletePreviewResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Router /customfilters/{id}/delete-preview [get]
func (ctrl *CustomFilterController) deletePreview(r gin.IRouter) {
	r.GET("/customfilters/:id/delete-preview", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		preview, err := ctrl.svc.DeletePreview(c.Request.Context(), caller, id)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, preview)
		return nil
	}))
}

func (ctrl *CustomFilterController) Register(r gin.IRouter) {
	ctrl.list(r)
	ctrl.getByID(r)
	ctrl.create(r)
	ctrl.update(r)
	ctrl.delete(r)
	ctrl.deletePreview(r)
}
