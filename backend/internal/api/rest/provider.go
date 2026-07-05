package rest

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/amyasnikov/iacinator/internal/api/rest/queryparams"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/service/provider"
)

type ProviderController struct {
	svc providerService
}

func NewProviderController(svc providerService) *ProviderController {
	return &ProviderController{svc: svc}
}

func (ctrl *ProviderController) list(r gin.IRouter) {
	r.GET("/infras/:id/providers", handlerWithId(func(c *gin.Context, caller user.User, infraID int64) error {
		var query queryparams.ProviderQuery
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

func (ctrl *ProviderController) update(r gin.IRouter) {
	r.PATCH("/providers/:id", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		var request provider.ProviderUpdateRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			return err
		}
		if err := ctrl.svc.Update(c.Request.Context(), caller, id, request); err != nil {
			return err
		}
		c.JSON(http.StatusOK, gin.H{"message": "provider updated"})
		return nil
	}))
}

func (ctrl *ProviderController) delete(r gin.IRouter) {
	r.DELETE("/providers/:id", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		if err := ctrl.svc.Delete(c.Request.Context(), caller, id); err != nil {
			return err
		}
		c.Status(http.StatusNoContent)
		return nil
	}))
}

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

func (ctrl *ProviderController) Register(r gin.IRouter) {
	ctrl.list(r)
	ctrl.getByID(r)
	ctrl.create(r)
	ctrl.update(r)
	ctrl.delete(r)
	ctrl.deletePreview(r)
}
