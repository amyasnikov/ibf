package rest

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/amyasnikov/iacinator/internal/api/rest/queryparams"
	"github.com/amyasnikov/iacinator/internal/domain/user"
)

type JobController struct {
	svc JobService
}

func NewJobController(svc JobService) *JobController {
	return &JobController{
		svc: svc,
	}
}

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

func (ctrl *JobController) getByID(r gin.IRouter) {
	r.GET("/jobs/:id", func(c *gin.Context) {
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
	ctrl.delete(r)
	ctrl.deletePreview(r)
}
