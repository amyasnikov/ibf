package rest

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/amyasnikov/infrabuf/internal/api/rest/queryparams"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/service/savedfilter"
)

type SavedFilterController struct {
	svc savedFilterService
}

func NewSavedFilterController(svc savedFilterService) *SavedFilterController {
	return &SavedFilterController{svc: svc}
}

// listByScope lists saved filters for a scope.
//
// @Summary List saved filters by scope
// @Tags savedfilters
// @Produce json
// @Param id path int true "Scope ID"
// @Param page query int false "Page number"
// @Param size query int false "Page size"
// @Success 200 {object} SavedFilterListResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /scopes/{id}/savedfilters [get]
func (ctrl *SavedFilterController) listByScope(r gin.IRouter) {
	r.GET("/scopes/:id/savedfilters", handlerWithId(func(c *gin.Context, caller user.User, scopeID int64) error {
		qset := extractQSet(c, caller, &queryparams.SavedFilterQSet{})
		items, err := ctrl.svc.ListByScope(c.Request.Context(), caller, scopeID, qset)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, items)
		return nil
	}))
}

// getByID gets a saved filter.
//
// @Summary Get saved filter
// @Tags savedfilters
// @Produce json
// @Param id path int true "Saved filter ID"
// @Success 200 {object} savedfilter.SavedFilter
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /savedfilters/{id} [get]
func (ctrl *SavedFilterController) getByID(r gin.IRouter) {
	r.GET("/savedfilters/:id", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		item, err := ctrl.svc.GetByID(c.Request.Context(), caller, id)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, item)
		return nil
	}))
}

// create creates a saved filter.
//
// @Summary Create saved filter
// @Tags savedfilters
// @Accept json
// @Produce json
// @Param request body savedfilter.CreateRequest true "Saved filter"
// @Success 201 {object} savedfilter.CreateResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /savedfilters [post]
func (ctrl *SavedFilterController) create(r gin.IRouter) {
	r.POST("/savedfilters", handler(func(c *gin.Context, caller user.User) error {
		var request savedfilter.CreateRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			return err
		}
		item, err := ctrl.svc.Create(c.Request.Context(), caller, request)
		if err != nil {
			return err
		}
		c.JSON(http.StatusCreated, item)
		return nil
	}))
}

// update updates a saved filter.
//
// @Summary Update saved filter
// @Tags savedfilters
// @Accept json
// @Produce json
// @Param id path int true "Saved filter ID"
// @Param request body savedfilter.UpdateRequest true "Saved filter patch"
// @Success 200 {object} MessageResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /savedfilters/{id} [patch]
func (ctrl *SavedFilterController) update(r gin.IRouter) {
	r.PATCH("/savedfilters/:id", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		var request savedfilter.UpdateRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			return err
		}
		if err := ctrl.svc.Update(c.Request.Context(), caller, id, request); err != nil {
			return err
		}
		c.JSON(http.StatusOK, MessageResponse{Message: "saved filter updated"})
		return nil
	}))
}

// delete deletes a saved filter.
//
// @Summary Delete saved filter
// @Tags savedfilters
// @Param id path int true "Saved filter ID"
// @Success 204
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /savedfilters/{id} [delete]
func (ctrl *SavedFilterController) delete(r gin.IRouter) {
	r.DELETE("/savedfilters/:id", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		if err := ctrl.svc.Delete(c.Request.Context(), caller, id); err != nil {
			return err
		}
		c.Status(http.StatusNoContent)
		return nil
	}))
}

// deletePreview previews saved-filter deletion.
//
// @Summary Preview saved-filter deletion
// @Tags savedfilters
// @Produce json
// @Param id path int true "Saved filter ID"
// @Success 200 {object} DeletePreviewResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /savedfilters/{id}/delete-preview [get]
func (ctrl *SavedFilterController) deletePreview(r gin.IRouter) {
	r.GET("/savedfilters/:id/delete-preview", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		preview, err := ctrl.svc.DeletePreview(c.Request.Context(), caller, id)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, preview)
		return nil
	}))
}

func (ctrl *SavedFilterController) Register(r gin.IRouter) {
	ctrl.listByScope(r)
	ctrl.getByID(r)
	ctrl.create(r)
	ctrl.update(r)
	ctrl.delete(r)
	ctrl.deletePreview(r)
}
