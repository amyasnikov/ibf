package rest

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/amyasnikov/iacinator/internal/api/rest/queryparams"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/service/data"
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
	r.GET("/teams/:id/datasources", handlerWithId(func(c *gin.Context, caller user.User, teamID int64) error {
		var query queryparams.DataSourceQuery
		if err := c.ShouldBindQuery(&query); err != nil {
			return err
		}
		opts, err := queryparams.ExtractOptions(&query)
		if err != nil {
			return err
		}
		items, err := ctrl.svc.List(c.Request.Context(), caller, teamID, opts...)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, items)
		return nil
	}))
}

func (ctrl *DataSourceController) getByID(r gin.IRouter) {
	r.GET("/datasources/:id", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		item, err := ctrl.svc.GetByID(c.Request.Context(), caller, id)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, item)
		return nil
	}))
}

func (ctrl *DataSourceController) create(r gin.IRouter) {
	r.POST("/teams/:id/datasources", handlerWithId(func(c *gin.Context, caller user.User, teamID int64) error {
		var request data.DataSourceCreateRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			return err
		}
		item, err := ctrl.svc.Create(c.Request.Context(), caller, teamID, request)
		if err != nil {
			return err
		}
		c.JSON(http.StatusCreated, item)
		return nil
	}))
}

func (ctrl *DataSourceController) update(r gin.IRouter) {
	r.PATCH("/datasources/:id", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		var request data.DataSourceUpdateRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			return err
		}
		err := ctrl.svc.Update(c.Request.Context(), caller, id, request)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, gin.H{"message": "data source updated"})
		return nil
	}))
}

func (ctrl *DataSourceController) delete(r gin.IRouter) {
	r.DELETE("/datasources/:id", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		err := ctrl.svc.Delete(c.Request.Context(), caller, id)
		if err != nil {
			return err
		}
		c.Status(http.StatusNoContent)
		return nil
	}))
}

func (ctrl *DataSourceController) deletePreview(r gin.IRouter) {
	r.GET("/datasources/:id/delete-preview", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		preview, err := ctrl.svc.DeletePreview(c.Request.Context(), caller, id)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, preview)
		return nil
	}))
}

func (ctrl *DataSourceController) scheduleSync(r gin.IRouter) {
	r.POST("/datasources/:id/sync", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		job, err := ctrl.svc.ScheduleSync(c.Request.Context(), caller, id)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, job)
		return nil
	}))
}

func (ctrl *DataSourceController) Register(r gin.IRouter) {
	ctrl.list(r)
	ctrl.getByID(r)
	ctrl.create(r)
	ctrl.update(r)
	ctrl.delete(r)
	ctrl.deletePreview(r)
	ctrl.scheduleSync(r)
}
