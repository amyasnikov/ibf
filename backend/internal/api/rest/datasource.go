package rest

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/amyasnikov/ibf/internal/api/rest/queryparams"
	"github.com/amyasnikov/ibf/internal/domain/user"
	"github.com/amyasnikov/ibf/internal/service/data"
)

type DataSourceController struct {
	svc dataSourceService
}

func NewDataSourceController(svc dataSourceService) *DataSourceController {
	return &DataSourceController{
		svc: svc,
	}
}

// list lists data sources readable by the caller.
//
// @Summary List data sources
// @Tags datasources
// @Produce json
// @Param page query int false "Page number"
// @Param size query int false "Page size"
// @Param q query string false "Search query"
// @Param sort query string false "Sort field"
// @Param name query string false "Name filter"
// @Param type query string false "Type filter"
// @Param mine query bool false "Only data sources owned by the caller's teams"
// @Param team query int false "Owning team ID filter"
// @Success 200 {object} DataSourceListResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /datasources [get]
func (ctrl *DataSourceController) list(r gin.IRouter) {
	r.GET("/datasources", handler(func(c *gin.Context, caller user.User) error {
		qset := extractQSet(c, caller, &queryparams.DataSourceQSet{})
		items, err := ctrl.svc.List(c.Request.Context(), caller, qset)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, items)
		return nil
	}))
}

// getByID gets a data source.
//
// @Summary Get data source
// @Tags datasources
// @Produce json
// @Param id path int true "Data source ID"
// @Success 200 {object} data.DataSource
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /datasources/{id} [get]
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

// create creates a data source in the owning team given in the request body.
//
// @Summary Create data source
// @Tags datasources
// @Accept json
// @Produce json
// @Param request body data.DataSourceCreateRequest true "Data source"
// @Success 201 {object} data.DataSourceCreateResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /datasources [post]
func (ctrl *DataSourceController) create(r gin.IRouter) {
	r.POST("/datasources", handler(func(c *gin.Context, caller user.User) error {
		var request data.DataSourceCreateRequest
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

// update updates a data source.
//
// @Summary Update data source
// @Tags datasources
// @Accept json
// @Produce json
// @Param id path int true "Data source ID"
// @Param request body data.DataSourceUpdateRequest true "Data source patch"
// @Success 200 {object} MessageResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /datasources/{id} [patch]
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
		c.JSON(http.StatusOK, MessageResponse{Message: "data source updated"})
		return nil
	}))
}

// delete deletes a data source.
//
// @Summary Delete data source
// @Tags datasources
// @Param id path int true "Data source ID"
// @Success 204
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /datasources/{id} [delete]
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

// deletePreview previews data source deletion.
//
// @Summary Preview data source deletion
// @Tags datasources
// @Produce json
// @Param id path int true "Data source ID"
// @Success 200 {object} DeletePreviewResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /datasources/{id}/delete-preview [get]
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

// scheduleSync schedules data source sync.
//
// @Summary Schedule data source sync
// @Tags datasources
// @Produce json
// @Param id path int true "Data source ID"
// @Success 200 {object} JobResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /datasources/{id}/sync [post]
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

func (ctrl *DataSourceController) Register(r ProtectedRoutes) {
	ctrl.list(r.Default)
	ctrl.getByID(r.Default)
	ctrl.create(r.Default)
	ctrl.update(r.Default)
	ctrl.delete(r.Default)
	ctrl.deletePreview(r.Default)
	ctrl.scheduleSync(r.Workflows)
}
