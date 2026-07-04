package rest

import (
	"errors"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/amyasnikov/iacinator/internal/api/rest/queryparams"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/service/infra"
)

type InfraTenantController struct {
	svc InfraTenantService
}

func NewInfraTenantController(svc InfraTenantService) *InfraTenantController {
	return &InfraTenantController{svc: svc}
}

func (ctrl *InfraTenantController) list(r gin.IRouter) {
	r.GET("/tenants", func(c *gin.Context) {
		var query queryparams.InfraTenantQuery
		if err := c.ShouldBindQuery(&query); err != nil {
			handleError(c, err)
			return
		}
		opts, err := queryparams.ExtractOptions(&query)
		if err != nil {
			handleError(c, err)
			return
		}
		items, err := ctrl.svc.List(c.Request.Context(), opts...)
		if err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, items)
	})
}

func (ctrl *InfraTenantController) getByID(r gin.IRouter) {
	r.GET("/tenants/:id", func(c *gin.Context) {
		id := extractID(c)
		if id <= 0 {
			return
		}
		item, err := ctrl.svc.GetByID(c.Request.Context(), id)
		if err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, item)
	})
}

func (ctrl *InfraTenantController) create(r gin.IRouter) {
	r.POST("/tenants", handler(func(c *gin.Context, caller user.User) error {
		var request infra.InfraTenantCreateRequest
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

func (ctrl *InfraTenantController) update(r gin.IRouter) {
	r.PATCH("/tenants/:id", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		var request infra.InfraTenantUpdateRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			return err
		}
		if err := ctrl.svc.Update(c.Request.Context(), caller, id, request); err != nil {
			return err
		}
		c.JSON(http.StatusOK, gin.H{"message": "tenant updated"})
		return nil
	}))
}

func (ctrl *InfraTenantController) delete(r gin.IRouter) {
	r.DELETE("/tenants/:id", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		if err := ctrl.svc.Delete(c.Request.Context(), caller, id); err != nil {
			return err
		}
		c.Status(http.StatusNoContent)
		return nil
	}))
}

func (ctrl *InfraTenantController) deletePreview(r gin.IRouter) {
	r.GET("/tenants/:id/delete-preview", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		preview, err := ctrl.svc.DeletePreview(c.Request.Context(), caller, id)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, preview)
		return nil
	}))
}

func (ctrl *InfraTenantController) calcDiff(r gin.IRouter) {
	r.POST("/tenants/:id/calcdiff", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		var request infra.InfraTenantApplyRequest
		if err := bindOptionalJSON(c, &request); err != nil {
			return err
		}
		job, err := ctrl.svc.ScheduleCalcDiff(c.Request.Context(), caller, id, request.BlockIDs)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, job)
		return nil
	}))
}

func (ctrl *InfraTenantController) apply(r gin.IRouter) {
	r.POST("/tenants/:id/apply", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		var request infra.InfraTenantApplyRequest
		if err := bindOptionalJSON(c, &request); err != nil {
			return err
		}
		job, err := ctrl.svc.ScheduleApply(c.Request.Context(), caller, id, request.BlockIDs)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, job)
		return nil
	}))
}

func bindOptionalJSON(c *gin.Context, obj any) error {
	if err := c.ShouldBindJSON(obj); err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	return nil
}

func (ctrl *InfraTenantController) Register(r gin.IRouter) {
	ctrl.list(r)
	ctrl.getByID(r)
	ctrl.create(r)
	ctrl.update(r)
	ctrl.delete(r)
	ctrl.deletePreview(r)
	ctrl.calcDiff(r)
	ctrl.apply(r)
}
