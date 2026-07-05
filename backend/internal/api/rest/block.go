package rest

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/amyasnikov/iacinator/internal/api/rest/queryparams"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/service/block"
)

type BlockController struct {
	svc blockService
}

func NewBlockController(svc blockService) *BlockController {
	return &BlockController{svc: svc}
}

func (ctrl *BlockController) listByTenant(r gin.IRouter) {
	r.GET("/tenants/:id/blocks", handlerWithId(func(c *gin.Context, caller user.User, tenantID int64) error {
		var query queryparams.BlockQuery
		if err := c.ShouldBindQuery(&query); err != nil {
			return err
		}
		opts, err := queryparams.ExtractOptions(&query)
		if err != nil {
			return err
		}
		items, err := ctrl.svc.List(c.Request.Context(), caller, tenantID, opts...)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, items)
		return nil
	}))
}

func (ctrl *BlockController) listByTemplate(r gin.IRouter) {
	r.GET("/blocktemplates/:id/blocks", handlerWithId(func(c *gin.Context, caller user.User, templateID int64) error {
		var query queryparams.BlockQuery
		if err := c.ShouldBindQuery(&query); err != nil {
			return err
		}
		opts, err := queryparams.ExtractOptions(&query)
		if err != nil {
			return err
		}
		items, err := ctrl.svc.ListByTemplate(c.Request.Context(), caller, templateID, opts...)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, items)
		return nil
	}))
}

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

func (ctrl *BlockController) create(r gin.IRouter) {
	r.POST("/tenants/:id/blocks", handlerWithId(func(c *gin.Context, caller user.User, tenantID int64) error {
		var request block.BlockCreateRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			return err
		}
		item, err := ctrl.svc.Create(c.Request.Context(), caller, tenantID, request)
		if err != nil {
			return err
		}
		c.JSON(http.StatusCreated, item)
		return nil
	}))
}

func (ctrl *BlockController) update(r gin.IRouter) {
	r.PATCH("/blocks/:id", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		var request block.BlockUpdateRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			return err
		}
		if err := ctrl.svc.Update(c.Request.Context(), caller, id, request); err != nil {
			return err
		}
		c.JSON(http.StatusOK, gin.H{"message": "block updated"})
		return nil
	}))
}

func (ctrl *BlockController) delete(r gin.IRouter) {
	r.DELETE("/blocks/:id", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		if err := ctrl.svc.Delete(c.Request.Context(), caller, id); err != nil {
			return err
		}
		c.Status(http.StatusNoContent)
		return nil
	}))
}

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
	ctrl.listByTenant(r)
	ctrl.listByTemplate(r)
	ctrl.getByID(r)
	ctrl.create(r)
	ctrl.update(r)
	ctrl.delete(r)
	ctrl.deletePreview(r)
}
