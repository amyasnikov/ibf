package rest

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/amyasnikov/iacinator/internal/api/rest/queryparams"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/service/block"
)

type BlockTemplateController struct {
	svc blockTemplateService
}

func NewBlockTemplateController(svc blockTemplateService) *BlockTemplateController {
	return &BlockTemplateController{svc: svc}
}

// list lists block templates for an infra.
//
// @Summary List block templates
// @Tags blocktemplates
// @Produce json
// @Param id path int true "Infra ID"
// @Param page query int false "Page number"
// @Param size query int false "Page size"
// @Param q query string false "Search query"
// @Param sort query string false "Sort field"
// @Param name query string false "Name filter"
// @Success 200 {object} BlockTemplateListResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Router /infras/{id}/blocktemplates [get]
func (ctrl *BlockTemplateController) list(r gin.IRouter) {
	r.GET("/infras/:id/blocktemplates", handlerWithId(func(c *gin.Context, caller user.User, infraID int64) error {
		var query queryparams.BlockTemplateQuery
		if err := c.ShouldBindQuery(&query); err != nil {
			return err
		}
		opts, err := queryparams.ExtractOptions(&query)
		if err != nil {
			return err
		}
		items, err := ctrl.svc.List(c.Request.Context(), caller, infraID, opts...)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, items)
		return nil
	}))
}

// getByID gets a block template.
//
// @Summary Get block template
// @Tags blocktemplates
// @Produce json
// @Param id path int true "Block template ID"
// @Success 200 {object} block.BlockTemplate
// @Failure default {object} ApiError
// @Security CookieAuth
// @Router /blocktemplates/{id} [get]
func (ctrl *BlockTemplateController) getByID(r gin.IRouter) {
	r.GET("/blocktemplates/:id", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		item, err := ctrl.svc.GetByID(c.Request.Context(), caller, id)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, item)
		return nil
	}))
}

// create creates a block template.
//
// @Summary Create block template
// @Tags blocktemplates
// @Accept json
// @Produce json
// @Param id path int true "Infra ID"
// @Param request body block.BlockTemplateCreateRequest true "Block template"
// @Success 201 {object} block.BlockTemplateCreateResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Router /infras/{id}/blocktemplates [post]
func (ctrl *BlockTemplateController) create(r gin.IRouter) {
	r.POST("/infras/:id/blocktemplates", handlerWithId(func(c *gin.Context, caller user.User, infraID int64) error {
		var request block.BlockTemplateCreateRequest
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

// update updates a block template.
//
// @Summary Update block template
// @Tags blocktemplates
// @Accept json
// @Produce json
// @Param id path int true "Block template ID"
// @Param request body block.BlockTemplateUpdateRequest true "Block template patch"
// @Success 200 {object} MessageResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Router /blocktemplates/{id} [patch]
func (ctrl *BlockTemplateController) update(r gin.IRouter) {
	r.PATCH("/blocktemplates/:id", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		var request block.BlockTemplateUpdateRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			return err
		}
		if err := ctrl.svc.Update(c.Request.Context(), caller, id, request); err != nil {
			return err
		}
		c.JSON(http.StatusOK, MessageResponse{Message: "block template updated"})
		return nil
	}))
}

// delete deletes a block template.
//
// @Summary Delete block template
// @Tags blocktemplates
// @Param id path int true "Block template ID"
// @Success 204
// @Failure default {object} ApiError
// @Security CookieAuth
// @Router /blocktemplates/{id} [delete]
func (ctrl *BlockTemplateController) delete(r gin.IRouter) {
	r.DELETE("/blocktemplates/:id", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		if err := ctrl.svc.Delete(c.Request.Context(), caller, id); err != nil {
			return err
		}
		c.Status(http.StatusNoContent)
		return nil
	}))
}

// deletePreview previews block template deletion.
//
// @Summary Preview block template deletion
// @Tags blocktemplates
// @Produce json
// @Param id path int true "Block template ID"
// @Success 200 {object} DeletePreviewResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Router /blocktemplates/{id}/delete-preview [get]
func (ctrl *BlockTemplateController) deletePreview(r gin.IRouter) {
	r.GET("/blocktemplates/:id/delete-preview", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		preview, err := ctrl.svc.DeletePreview(c.Request.Context(), caller, id)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, preview)
		return nil
	}))
}

func (ctrl *BlockTemplateController) Register(r gin.IRouter) {
	ctrl.list(r)
	ctrl.getByID(r)
	ctrl.create(r)
	ctrl.update(r)
	ctrl.delete(r)
	ctrl.deletePreview(r)
}
