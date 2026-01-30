package rest

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/amyasnikov/iacinator/internal/service/crudservice"
)

type DataSourceController struct {
	svc DataSourceService
}

func NewDataSourceController(svc DataSourceService) *DataSourceController {
	return &DataSourceController{
		svc: svc,
	}
}

func (ctrl *DataSourceController) list(r gin.IRouter) {
	r.GET("/datasources", func(c *gin.Context) {
		var query pageQuery
		if err := c.BindQuery(&query); err != nil {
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

func (ctrl *DataSourceController) getByID(r gin.IRouter) {
	r.GET("/datasources/:id", func(c *gin.Context) {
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

func (ctrl *DataSourceController) create(r gin.IRouter) {
	r.POST("/datasources", func(c *gin.Context) {
		var request crudservice.DataSourceCreateRequest
		if err := c.BindJSON(&request); err != nil {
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

func (ctrl *DataSourceController) update(r gin.IRouter) {
	r.PATCH("/datasources/:id", func(c *gin.Context) {
		id := extractID(c)
		if id <= 0 {
			return
		}
		var request crudservice.DataSourceUpdateRequest
		if err := c.BindJSON(&request); err != nil {
			handleError(c, err)
			return
		}
		err := ctrl.svc.Update(c.Request.Context(), id, request)
		if err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "data source updated"})
	})
}

func (ctrl *DataSourceController) delete(r gin.IRouter) {
	r.DELETE("/datasources/:id", func(c *gin.Context) {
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

func (ctrl *DataSourceController) scheduleSync(r gin.IRouter) {
	r.POST("/datasources/:id/sync", func(c *gin.Context) {
		id := extractID(c)
		if id <= 0 {
			return
		}
		job, err := ctrl.svc.ScheduleSync(c.Request.Context(), id)
		if err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, job)
	})
}

func (ctrl *DataSourceController) Register(r gin.IRouter) {
	ctrl.list(r)
	ctrl.getByID(r)
	ctrl.create(r)
	ctrl.update(r)
	ctrl.delete(r)
	ctrl.scheduleSync(r)
}
