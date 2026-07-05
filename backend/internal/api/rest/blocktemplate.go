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

func (ctrl *BlockTemplateController) update(r gin.IRouter) {
	r.PATCH("/blocktemplates/:id", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		var request block.BlockTemplateUpdateRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			return err
		}
		if err := ctrl.svc.Update(c.Request.Context(), caller, id, request); err != nil {
			return err
		}
		c.JSON(http.StatusOK, gin.H{"message": "block template updated"})
		return nil
	}))
}

func (ctrl *BlockTemplateController) delete(r gin.IRouter) {
	r.DELETE("/blocktemplates/:id", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		if err := ctrl.svc.Delete(c.Request.Context(), caller, id); err != nil {
			return err
		}
		c.Status(http.StatusNoContent)
		return nil
	}))
}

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
