package rest

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/amyasnikov/iacinator/internal/api/rest/queryparams"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/service/provider"
)

type ProviderTypeController struct {
	svc ProviderTypeService
}

func NewProviderTypeController(svc ProviderTypeService) *ProviderTypeController {
	return &ProviderTypeController{svc: svc}
}

func (ctrl *ProviderTypeController) list(r gin.IRouter) {
	r.GET("/infras/:id/providertypes", handlerWithId(func(c *gin.Context, caller user.User, infraID int64) error {
		var query queryparams.ProviderTypeQuery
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

func (ctrl *ProviderTypeController) update(r gin.IRouter) {
	r.PATCH("/providertypes/:id", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		var request provider.ProviderTypeUpdateRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			return err
		}
		if err := ctrl.svc.Update(c.Request.Context(), caller, id, request); err != nil {
			return err
		}
		c.JSON(http.StatusOK, gin.H{"message": "provider type updated"})
		return nil
	}))
}

func (ctrl *ProviderTypeController) delete(r gin.IRouter) {
	r.DELETE("/providertypes/:id", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		if err := ctrl.svc.Delete(c.Request.Context(), caller, id); err != nil {
			return err
		}
		c.Status(http.StatusNoContent)
		return nil
	}))
}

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

func (ctrl *ProviderTypeController) Register(r gin.IRouter) {
	ctrl.list(r)
	ctrl.getByID(r)
	ctrl.create(r)
	ctrl.update(r)
	ctrl.delete(r)
	ctrl.deletePreview(r)
	ctrl.scheduleSchemaSync(r)
}
