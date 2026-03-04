package rest

import (
	"net/http"

	"github.com/gin-gonic/gin"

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
		var query pageQuery
		if err := c.ShouldBindQuery(&query); err != nil {
			handleError(c, err)
			return
		}
		items, err := ctrl.svc.List(c.Request.Context(), query.Page, query.Size)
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
	r.POST("/infras", func(c *gin.Context) {
		var request infra.InfraCreateRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			handleError(c, err)
			return
		}
		item, err := ctrl.svc.Create(c.Request.Context(), request)
		if err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusCreated, item)
	})
}

func (ctrl *InfraController) update(r gin.IRouter) {
	r.PATCH("/infras/:id", func(c *gin.Context) {
		id := extractID(c)
		if id <= 0 {
			return
		}
		var request infra.InfraUpdateRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			handleError(c, err)
			return
		}
		err := ctrl.svc.Update(c.Request.Context(), id, request)
		if err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "infra updated"})
	})
}

func (ctrl *InfraController) delete(r gin.IRouter) {
	r.DELETE("/infras/:id", func(c *gin.Context) {
		id := extractID(c)
		if id <= 0 {
			return
		}
		err := ctrl.svc.Delete(c.Request.Context(), id)
		if err != nil {
			handleError(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	})
}

func (ctrl *InfraController) Register(r gin.IRouter) {
	ctrl.list(r)
	ctrl.getByID(r)
	ctrl.create(r)
	ctrl.update(r)
	ctrl.delete(r)
}
