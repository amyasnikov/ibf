package rest

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/amyasnikov/infrabuf/internal/api/rest/queryparams"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/service/data"
)

type DataFileController struct {
	svc dataFileService
}

func NewDataFileController(svc dataFileService) *DataFileController {
	return &DataFileController{
		svc: svc,
	}
}

// list lists data files.
//
// @Summary List data files
// @Tags files
// @Produce json
// @Param id path int true "Data source ID"
// @Param page query int false "Page number"
// @Param size query int false "Page size"
// @Param q query string false "Search query"
// @Param sort query string false "Sort field"
// @Param path query string false "Path filter"
// @Success 200 {object} DataFileListResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /datasources/{id}/files [get]
func (ctrl *DataFileController) list(r gin.IRouter) {
	r.GET("/datasources/:id/files", handlerWithId(func(c *gin.Context, caller user.User, datasourceID int64) error {
		qset := extractQSet(c, caller, &queryparams.DataFileQSet{})
		items, err := ctrl.svc.List(c.Request.Context(), caller, datasourceID, qset)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, items)
		return nil
	}))
}

// getByID gets a data file.
//
// @Summary Get data file
// @Tags files
// @Produce json
// @Param id path int true "File ID"
// @Success 200 {object} data.DataFileFull
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /files/{id} [get]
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

// create creates a data file.
//
// @Summary Create data file
// @Tags files
// @Accept json
// @Produce json
// @Param id path int true "Data source ID"
// @Param request body data.DataFileCreateRequest true "Data file"
// @Success 201 {object} data.DataFileCreateResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /datasources/{id}/files [post]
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

// update updates a data file.
//
// @Summary Update data file
// @Tags files
// @Accept json
// @Produce json
// @Param id path int true "File ID"
// @Param request body data.DataFileUpdateRequest true "Data file patch"
// @Success 200 {object} MessageResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /files/{id} [patch]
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
		c.JSON(http.StatusOK, MessageResponse{Message: "data file updated"})
		return nil
	}))
}

// delete deletes a data file.
//
// @Summary Delete data file
// @Tags files
// @Param id path int true "File ID"
// @Success 204
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /files/{id} [delete]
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

// deletePreview previews data file deletion.
//
// @Summary Preview data file deletion
// @Tags files
// @Produce json
// @Param id path int true "File ID"
// @Success 200 {object} DeletePreviewResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /files/{id}/delete-preview [get]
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
