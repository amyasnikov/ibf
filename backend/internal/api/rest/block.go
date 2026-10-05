package rest

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/amyasnikov/infrabuf/internal/api/rest/queryparams"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/service/block"
)

type BlockController struct {
	svc blockService
}

func NewBlockController(svc blockService) *BlockController {
	return &BlockController{svc: svc}
}

// listByScope lists blocks for a scope.
//
// @Summary List blocks by scope
// @Tags blocks
// @Produce json
// @Param id path int true "Scope ID"
// @Param page query int false "Page number"
// @Param size query int false "Page size"
// @Param q query string false "Search query"
// @Param sort query string false "Sort field"
// @Param saved_filter query int false "Saved filter ID"
// @Param block_template query int false "Block template ID"
// @Param block_template__in query []int false "Block template IDs"
// @Param name query string false "Name filter"
// @Param name__regex query string false "Name regular expression"
// @Param status query string false "Status filter" Enums(new, applied, changed)
// @Param requires_validation query bool false "Requires validation filter"
// @Success 200 {object} BlockListResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /scopes/{id}/blocks [get]
func (ctrl *BlockController) listByScope(r gin.IRouter) {
	r.GET("/scopes/:id/blocks", handlerWithId(func(c *gin.Context, caller user.User, scopeID int64) error {
		qset := extractQSet(c, caller, &queryparams.BlockQSet{})
		items, err := ctrl.svc.List(c.Request.Context(), caller, scopeID, qset)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, items)
		return nil
	}))
}

// listByTemplate lists blocks for a block template.
//
// @Summary List blocks by template
// @Tags blocks
// @Produce json
// @Param id path int true "Block template ID"
// @Param page query int false "Page number"
// @Param size query int false "Page size"
// @Param q query string false "Search query"
// @Param sort query string false "Sort field"
// @Param block_template query int false "Block template ID"
// @Param block_template__in query []int false "Block template IDs"
// @Param name query string false "Name filter"
// @Param name__regex query string false "Name regular expression"
// @Param status query string false "Status filter" Enums(new, applied, changed)
// @Param requires_validation query bool false "Requires validation filter"
// @Success 200 {object} BlockListResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /blocktemplates/{id}/blocks [get]
func (ctrl *BlockController) listByTemplate(r gin.IRouter) {
	r.GET("/blocktemplates/:id/blocks", handlerWithId(func(c *gin.Context, caller user.User, templateID int64) error {
		qset := extractQSet(c, caller, &queryparams.BlockQSet{})
		items, err := ctrl.svc.ListByTemplate(c.Request.Context(), caller, templateID, qset)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, items)
		return nil
	}))
}

// getByID gets a block.
//
// @Summary Get block
// @Tags blocks
// @Produce json
// @Param id path int true "Block ID"
// @Success 200 {object} block.Block
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /blocks/{id} [get]
func (ctrl *BlockController) getByID(r gin.IRouter) {
	r.GET("/blocks/:id", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		item, err := ctrl.svc.GetByID(c.Request.Context(), caller, id)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, item)
		return nil
	}))
}

// create creates a block.
//
// @Summary Create block
// @Tags blocks
// @Accept json
// @Produce json
// @Param id path int true "Scope ID"
// @Param request body block.BlockCreateRequest true "Block"
// @Success 201 {object} block.BlockCreateResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /scopes/{id}/blocks [post]
func (ctrl *BlockController) create(r gin.IRouter) {
	r.POST("/scopes/:id/blocks", handlerWithId(func(c *gin.Context, caller user.User, scopeID int64) error {
		var request block.BlockCreateRequest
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

// update updates a block.
//
// @Summary Update block
// @Tags blocks
// @Accept json
// @Produce json
// @Param id path int true "Block ID"
// @Param request body block.BlockUpdateRequest true "Block patch"
// @Success 200 {object} MessageResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /blocks/{id} [patch]
func (ctrl *BlockController) update(r gin.IRouter) {
	r.PATCH("/blocks/:id", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		var request block.BlockUpdateRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			return err
		}
		if err := ctrl.svc.Update(c.Request.Context(), caller, id, request); err != nil {
			return err
		}
		c.JSON(http.StatusOK, MessageResponse{Message: "block updated"})
		return nil
	}))
}

// delete deletes a block.
//
// @Summary Delete block
// @Tags blocks
// @Param id path int true "Block ID"
// @Success 204
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /blocks/{id} [delete]
func (ctrl *BlockController) delete(r gin.IRouter) {
	r.DELETE("/blocks/:id", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		if err := ctrl.svc.Delete(c.Request.Context(), caller, id); err != nil {
			return err
		}
		c.Status(http.StatusNoContent)
		return nil
	}))
}

// deletePreview previews block deletion.
//
// @Summary Preview block deletion
// @Tags blocks
// @Produce json
// @Param id path int true "Block ID"
// @Success 200 {object} DeletePreviewResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /blocks/{id}/delete-preview [get]
func (ctrl *BlockController) deletePreview(r gin.IRouter) {
	r.GET("/blocks/:id/delete-preview", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		preview, err := ctrl.svc.DeletePreview(c.Request.Context(), caller, id)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, preview)
		return nil
	}))
}

func (ctrl *BlockController) Register(r gin.IRouter) {
	ctrl.listByScope(r)
	ctrl.listByTemplate(r)
	ctrl.getByID(r)
	ctrl.create(r)
	ctrl.update(r)
	ctrl.delete(r)
	ctrl.deletePreview(r)
}
