package rest

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/amyasnikov/iacinator/internal/api/rest/queryparams"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/service/infra"
)

type InfraController struct {
	svc InfraService
}

func NewInfraController(svc InfraService) *InfraController {
	return &InfraController{svc: svc}
}

func (ctrl *InfraController) list(r gin.IRouter) {
	r.GET("/infras", func(c *gin.Context) {
		var query queryparams.InfraQuery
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

func (ctrl *InfraController) getByID(r gin.IRouter) {
	r.GET("/infras/:id", func(c *gin.Context) {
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

func (ctrl *InfraController) create(r gin.IRouter) {
	r.POST("/infras", handler(func(c *gin.Context, caller user.User) error {
		var request infra.InfraCreateRequest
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

func (ctrl *InfraController) update(r gin.IRouter) {
	r.PATCH("/infras/:id", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		var request infra.InfraUpdateRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			return err
		}
		err := ctrl.svc.Update(c.Request.Context(), caller, id, request)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, gin.H{"message": "infra updated"})
		return nil
	}))
}

func (ctrl *InfraController) delete(r gin.IRouter) {
	r.DELETE("/infras/:id", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		err := ctrl.svc.Delete(c.Request.Context(), caller, id)
		if err != nil {
			return err
		}
		c.Status(http.StatusNoContent)
		return nil
	}))
}

func (ctrl *InfraController) deletePreview(r gin.IRouter) {
	r.GET("/infras/:id/delete-preview", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		preview, err := ctrl.svc.DeletePreview(c.Request.Context(), caller, id)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, preview)
		return nil
	}))
}

func (ctrl *InfraController) Register(r gin.IRouter) {
	ctrl.list(r)
	ctrl.getByID(r)
	ctrl.create(r)
	ctrl.update(r)
	ctrl.delete(r)
	ctrl.deletePreview(r)
}
