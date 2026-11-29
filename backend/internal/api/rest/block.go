package rest

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/amyasnikov/ibf/internal/api/rest/queryparams"
	"github.com/amyasnikov/ibf/internal/domain/user"
	"github.com/amyasnikov/ibf/internal/service/block"
)

type BlockController struct {
	svc blockService
}

func NewBlockController(svc blockService) *BlockController {
	return &BlockController{svc: svc}
}

// list lists blocks for an infra.
//
// @Summary List blocks
// @Tags blocks
// @Produce json
// @Param id path int true "Infra ID"
// @Param id query int false "Block ID"
// @Param page query int false "Page number"
// @Param size query int false "Page size"
// @Param q query string false "Search query"
// @Param sort query string false "Sort field"
// @Param saved_filter query int false "Saved filter ID"
// @Param scope query int false "Scope ID"
// @Param scope__in query []int false "Scope IDs"
// @Param block_template query int false "Block template ID"
// @Param block_template__in query []int false "Block template IDs"
// @Param name query string false "Name filter"
// @Param name__regex query string false "Name regular expression"
// @Param status query string false "Status filter" Enums(new, applied, changed)
// @Param owner_managed query bool false "Owner-managed filter"
// @Success 200 {object} BlockListResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /infras/{id}/blocks [get]
func (ctrl *BlockController) list(r gin.IRouter) {
	r.GET("/infras/:id/blocks", handlerWithId(func(c *gin.Context, caller user.User, infraID int64) error {
		qset := extractQSet(c, caller, &queryparams.BlockQSet{})
		items, err := ctrl.svc.List(c.Request.Context(), caller, infraID, qset)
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
// @Param request body block.BlockCreateRequest true "Block"
// @Success 201 {object} block.BlockCreateResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /blocks [post]
func (ctrl *BlockController) create(r gin.IRouter) {
	r.POST("/blocks", handler(func(c *gin.Context, caller user.User) error {
		var request block.BlockCreateRequest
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

func (ctrl *BlockController) Register(r ProtectedRoutes) {
	ctrl.list(r.Default)
	ctrl.getByID(r.Default)
	ctrl.create(r.Default)
	ctrl.update(r.Default)
	ctrl.delete(r.Default)
	ctrl.deletePreview(r.Default)
}
