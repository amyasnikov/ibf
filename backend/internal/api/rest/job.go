package rest

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/amyasnikov/iacinator/internal/api/rest/queryparams"
	"github.com/amyasnikov/iacinator/internal/domain/user"
)

type JobController struct {
	svc jobService
}

func NewJobController(svc jobService) *JobController {
	return &JobController{
		svc: svc,
	}
}

// list lists jobs.
//
// @Summary List jobs
// @Tags jobs
// @Produce json
// @Param page query int false "Page number"
// @Param size query int false "Page size"
// @Param q query string false "Search query"
// @Param sort query string false "Sort field"
// @Param status query string false "Status filter"
// @Param workflow query string false "Workflow filter"
// @Success 200 {object} JobListResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Router /jobs [get]
func (ctrl *JobController) list(r gin.IRouter) {
	r.GET("/jobs", func(c *gin.Context) {
		var query queryparams.JobQuery
		if err := c.ShouldBindQuery(&query); err != nil {
			handleError(c, err)
			return
		}
		opts, err := queryparams.ExtractOptions(&query)
		if err != nil {
			handleError(c, err)
			return
		}
		items, err := ctrl.svc.GetAllPage(c.Request.Context(), opts...)
		if err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, items)
	})
}

// getByID gets a job.
//
// @Summary Get job
// @Tags jobs
// @Produce json
// @Param id path int true "Job ID"
// @Success 200 {object} JobResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Router /jobs/{id} [get]
func (ctrl *JobController) getByID(r gin.IRouter) {
	r.GET("/jobs/:id", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		item, err := ctrl.svc.GetByID(c.Request.Context(), caller, id)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, item)
		return nil
	}))
}

// delete deletes a job.
//
// @Summary Delete job
// @Tags jobs
// @Param id path int true "Job ID"
// @Success 204
// @Failure default {object} ApiError
// @Security CookieAuth
// @Router /jobs/{id} [delete]
func (ctrl *JobController) delete(r gin.IRouter) {
	r.DELETE("/jobs/:id", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		err := ctrl.svc.Delete(c.Request.Context(), caller, id)
		if err != nil {
			return err
		}
		c.Status(http.StatusNoContent)
		return nil
	}))
}

// cancel cancels a pending or running job.
//
// @Summary Cancel job
// @Tags jobs
// @Produce json
// @Param id path int true "Job ID"
// @Success 200 {object} MessageResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Router /jobs/{id}/cancel [post]
func (ctrl *JobController) cancel(r gin.IRouter) {
	r.POST("/jobs/:id/cancel", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		if err := ctrl.svc.Cancel(c.Request.Context(), caller, id); err != nil {
			return err
		}
		c.JSON(http.StatusOK, MessageResponse{Message: fmt.Sprintf("job %d cancelled", id)})
		return nil
	}))
}

// deletePreview previews job deletion.
//
// @Summary Preview job deletion
// @Tags jobs
// @Produce json
// @Param id path int true "Job ID"
// @Success 200 {object} DeletePreviewResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Router /jobs/{id}/delete-preview [get]
func (ctrl *JobController) deletePreview(r gin.IRouter) {
	r.GET("/jobs/:id/delete-preview", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		preview, err := ctrl.svc.DeletePreview(c.Request.Context(), caller, id)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, preview)
		return nil
	}))
}

func (ctrl *JobController) Register(r gin.IRouter) {
	ctrl.list(r)
	ctrl.getByID(r)
	ctrl.cancel(r)
	ctrl.delete(r)
	ctrl.deletePreview(r)
}
