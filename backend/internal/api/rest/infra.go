package rest

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/amyasnikov/iacinator/internal/api/rest/queryparams"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service/infra"
)

type InfraController struct {
	svc infraService
}

func NewInfraController(svc infraService) *InfraController {
	return &InfraController{svc: svc}
}

// list lists infras.
//
// @Summary List infras
// @Tags infras
// @Produce json
// @Param page query int false "Page number"
// @Param size query int false "Page size"
// @Param q query string false "Search query"
// @Param sort query string false "Sort field"
// @Param name query string false "Name filter"
// @Param type query string false "Type filter"
// @Param mine query bool false "Only infras owned by the caller's teams"
// @Success 200 {object} InfraListResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Router /infras [get]
func (ctrl *InfraController) list(r gin.IRouter) {
	r.GET("/infras", handler(func(c *gin.Context, caller user.User) error {
		var query struct {
			queryparams.InfraQuery
			Mine bool `form:"mine"`
		}
		if err := c.ShouldBindQuery(&query); err != nil {
			return err
		}
		opts, err := queryparams.ExtractOptions(&query.InfraQuery)
		if err != nil {
			return err
		}
		if query.Mine {
			opts = append(opts, repository.WithTeamAccess(caller.ID))
		}
		items, err := ctrl.svc.List(c.Request.Context(), opts...)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, items)
		return nil
	}))
}

// getByID gets an infra.
//
// @Summary Get infra
// @Tags infras
// @Produce json
// @Param id path int true "Infra ID"
// @Success 200 {object} infra.Infra
// @Failure default {object} ApiError
// @Security CookieAuth
// @Router /infras/{id} [get]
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

// create creates an infra.
//
// @Summary Create infra
// @Tags infras
// @Accept json
// @Produce json
// @Param request body infra.InfraCreateRequest true "Infra"
// @Success 201 {object} infra.InfraCreateResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Router /infras [post]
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

// update updates an infra.
//
// @Summary Update infra
// @Tags infras
// @Accept json
// @Produce json
// @Param id path int true "Infra ID"
// @Param request body infra.InfraUpdateRequest true "Infra patch"
// @Success 200 {object} MessageResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Router /infras/{id} [patch]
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
		c.JSON(http.StatusOK, MessageResponse{Message: "infra updated"})
		return nil
	}))
}

// delete deletes an infra.
//
// @Summary Delete infra
// @Tags infras
// @Param id path int true "Infra ID"
// @Success 204
// @Failure default {object} ApiError
// @Security CookieAuth
// @Router /infras/{id} [delete]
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

// deletePreview previews infra deletion.
//
// @Summary Preview infra deletion
// @Tags infras
// @Produce json
// @Param id path int true "Infra ID"
// @Success 200 {object} DeletePreviewResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Router /infras/{id}/delete-preview [get]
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
