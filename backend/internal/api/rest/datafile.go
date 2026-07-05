package rest

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/amyasnikov/iacinator/internal/api/rest/queryparams"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/service/data"
)

type DataFileController struct {
	svc dataFileService
}

func NewDataFileController(svc dataFileService) *DataFileController {
	return &DataFileController{
		svc: svc,
	}
}

func (ctrl *DataFileController) list(r gin.IRouter) {
	r.GET("/datasources/:id/files", handlerWithId(func(c *gin.Context, caller user.User, datasourceID int64) error {
		var query queryparams.DataFileQuery
		if err := c.ShouldBindQuery(&query); err != nil {
			return err
		}
		opts, err := queryparams.ExtractOptions(&query)
		if err != nil {
			return err
		}
		items, err := ctrl.svc.List(c.Request.Context(), caller, datasourceID, opts...)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, items)
		return nil
	}))
}

func (ctrl *DataFileController) getByID(r gin.IRouter) {
	r.GET("/files/:id", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		item, err := ctrl.svc.GetByID(c.Request.Context(), caller, id)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, item)
		return nil
	}))
}

func (ctrl *DataFileController) create(r gin.IRouter) {
	r.POST("/datasources/:id/files", handlerWithId(func(c *gin.Context, caller user.User, datasourceID int64) error {
		var request data.DataFileCreateRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			return err
		}
		item, err := ctrl.svc.Create(c.Request.Context(), caller, datasourceID, request)
		if err != nil {
			return err
		}
		c.JSON(http.StatusCreated, item)
		return nil
	}))
}

func (ctrl *DataFileController) update(r gin.IRouter) {
	r.PATCH("/files/:id", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		var request data.DataFileUpdateRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			return err
		}
		err := ctrl.svc.Update(c.Request.Context(), caller, id, request)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, gin.H{"message": "data file updated"})
		return nil
	}))
}

func (ctrl *DataFileController) delete(r gin.IRouter) {
	r.DELETE("/files/:id", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		err := ctrl.svc.Delete(c.Request.Context(), caller, id)
		if err != nil {
			return err
		}
		c.Status(http.StatusNoContent)
		return nil
	}))
}

func (ctrl *DataFileController) deletePreview(r gin.IRouter) {
	r.GET("/files/:id/delete-preview", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		preview, err := ctrl.svc.DeletePreview(c.Request.Context(), caller, id)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, preview)
		return nil
	}))
}

func (ctrl *DataFileController) Register(r gin.IRouter) {
	ctrl.list(r)
	ctrl.getByID(r)
	ctrl.create(r)
	ctrl.update(r)
	ctrl.delete(r)
	ctrl.deletePreview(r)
}
