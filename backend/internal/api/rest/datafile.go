package rest

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/amyasnikov/iacinator/internal/service/crudservice"
)

type DataFileController struct {
	svc DataFileService
}

func NewDataFileController(svc DataFileService) *DataFileController {
	return &DataFileController{
		svc: svc,
	}
}

func (ctrl *DataFileController) list(r gin.IRouter) {
	r.GET("/datasources/:datasource_id/files", func(c *gin.Context) {
		datasourceID := extractDataSourceID(c)
		if datasourceID <= 0 {
			return
		}
		var query pageQuery
		if err := c.BindQuery(&query); err != nil {
			handleError(c, err)
			return
		}
		items, err := ctrl.svc.List(c.Request.Context(), datasourceID, query.Page, query.Size)
		if err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, items)
	})
}

func (ctrl *DataFileController) getByID(r gin.IRouter) {
	r.GET("/files/:id", func(c *gin.Context) {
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

func (ctrl *DataFileController) create(r gin.IRouter) {
	r.POST("/datasources/:datasource_id/files", func(c *gin.Context) {
		datasourceID := extractDataSourceID(c)
		if datasourceID <= 0 {
			return
		}
		var request crudservice.DataFileCreateRequest
		if err := c.BindJSON(&request); err != nil {
			handleError(c, err)
			return
		}
		item, err := ctrl.svc.Create(c.Request.Context(), datasourceID, request)
		if err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusCreated, item)
	})
}

func (ctrl *DataFileController) update(r gin.IRouter) {
	r.PATCH("/files/:id", func(c *gin.Context) {
		id := extractID(c)
		if id <= 0 {
			return
		}
		var request crudservice.DataFileUpdateRequest
		if err := c.BindJSON(&request); err != nil {
			handleError(c, err)
			return
		}
		err := ctrl.svc.Update(c.Request.Context(), id, request)
		if err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "data file updated"})
	})
}

func (ctrl *DataFileController) delete(r gin.IRouter) {
	r.DELETE("/files/:id", func(c *gin.Context) {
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

func (ctrl *DataFileController) Register(r gin.IRouter) {
	ctrl.list(r)
	ctrl.getByID(r)
	ctrl.create(r)
	ctrl.update(r)
	ctrl.delete(r)
}
