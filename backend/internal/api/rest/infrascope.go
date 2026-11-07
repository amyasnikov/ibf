package rest

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/amyasnikov/infrabuf/internal/api/rest/queryparams"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/service/infra"
)

type InfraScopeController struct {
	svc infraScopeService
}

func NewInfraScopeController(svc infraScopeService) *InfraScopeController {
	return &InfraScopeController{svc: svc}
}

// list lists scopes.
//
// @Summary List scopes
// @Tags scopes
// @Produce json
// @Param page query int false "Page number"
// @Param size query int false "Page size"
// @Param q query string false "Search query"
// @Param sort query string false "Sort field"
// @Param infra query int false "Infra filter"
// @Param name query string false "Name filter"
// @Param mine query bool false "Only scopes owned by or granted to the caller's teams"
// @Success 200 {object} InfraScopeListResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /scopes [get]
func (ctrl *InfraScopeController) list(r gin.IRouter) {
	r.GET("/scopes", handler(func(c *gin.Context, caller user.User) error {
		qset := extractQSet(c, caller, &queryparams.InfraScopeQSet{})
		items, err := ctrl.svc.List(c.Request.Context(), qset)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, items)
		return nil
	}))
}

// getByID gets a scope.
//
// @Summary Get scope
// @Tags scopes
// @Produce json
// @Param id path int true "Scope ID"
// @Success 200 {object} infra.InfraScope
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /scopes/{id} [get]
func (ctrl *InfraScopeController) getByID(r gin.IRouter) {
	r.GET("/scopes/:id", func(c *gin.Context) {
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

// create creates a scope.
//
// @Summary Create scope
// @Tags scopes
// @Accept json
// @Produce json
// @Param request body infra.InfraScopeCreateRequest true "Scope"
// @Success 201 {object} infra.InfraScopeCreateResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /scopes [post]
func (ctrl *InfraScopeController) create(r gin.IRouter) {
	r.POST("/scopes", handler(func(c *gin.Context, caller user.User) error {
		var request infra.InfraScopeCreateRequest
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

// update updates a scope.
//
// @Summary Update scope
// @Tags scopes
// @Accept json
// @Produce json
// @Param id path int true "Scope ID"
// @Param request body infra.InfraScopeUpdateRequest true "Scope patch"
// @Success 200 {object} MessageResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /scopes/{id} [patch]
func (ctrl *InfraScopeController) update(r gin.IRouter) {
	r.PATCH("/scopes/:id", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		var request infra.InfraScopeUpdateRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			return err
		}
		if err := ctrl.svc.Update(c.Request.Context(), caller, id, request); err != nil {
			return err
		}
		c.JSON(http.StatusOK, MessageResponse{Message: "scope updated"})
		return nil
	}))
}

// delete deletes a scope.
//
// @Summary Delete scope
// @Tags scopes
// @Param id path int true "Scope ID"
// @Success 204
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /scopes/{id} [delete]
func (ctrl *InfraScopeController) delete(r gin.IRouter) {
	r.DELETE("/scopes/:id", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		if err := ctrl.svc.Delete(c.Request.Context(), caller, id); err != nil {
			return err
		}
		c.Status(http.StatusNoContent)
		return nil
	}))
}

// deletePreview previews scope deletion.
//
// @Summary Preview scope deletion
// @Tags scopes
// @Produce json
// @Param id path int true "Scope ID"
// @Success 200 {object} DeletePreviewResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /scopes/{id}/delete-preview [get]
func (ctrl *InfraScopeController) deletePreview(r gin.IRouter) {
	r.GET("/scopes/:id/delete-preview", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		preview, err := ctrl.svc.DeletePreview(c.Request.Context(), caller, id)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, preview)
		return nil
	}))
}

// calcDiff schedules diff calculation.
//
// @Summary Schedule scope diff
// @Tags scopes
// @Accept json
// @Produce json
// @Param id path int true "Scope ID"
// @Param request body infra.InfraScopeApplyRequest false "Block filter"
// @Success 200 {object} JobResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /scopes/{id}/calcdiff [post]
func (ctrl *InfraScopeController) calcDiff(r gin.IRouter) {
	r.POST("/scopes/:id/calcdiff", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		var request infra.InfraScopeApplyRequest
		if err := bindOptionalJSON(c, &request); err != nil {
			return err
		}
		job, err := ctrl.svc.ScheduleCalcDiff(c.Request.Context(), caller, id, request.BlockIDs)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, job)
		return nil
	}))
}

// applyPlanned schedules a verified scope apply.
//
// @Summary Schedule planned scope apply
// @Tags scopes
// @Accept json
// @Produce json
// @Param id path int true "Scope ID"
// @Param request body infra.InfraScopeApplyPlannedRequest true "Diff job"
// @Success 200 {object} JobResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /scopes/{id}/applyplanned [post]
func (ctrl *InfraScopeController) applyPlanned(r gin.IRouter) {
	r.POST("/scopes/:id/applyplanned", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		var request infra.InfraScopeApplyPlannedRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			return err
		}
		job, err := ctrl.svc.ScheduleApplyPlanned(c.Request.Context(), caller, id, request.PlanJobID)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, job)
		return nil
	}))
}

// calcImport schedules import resource discovery.
//
// @Summary Schedule import resource discovery
// @Tags scopes
// @Accept json
// @Produce json
// @Param id path int true "Scope ID"
// @Param request body infra.InfraScopeCalcImportRequest true "New blocks"
// @Success 200 {object} JobResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /scopes/{id}/calcimport [post]
func (ctrl *InfraScopeController) calcImport(r gin.IRouter) {
	r.POST("/scopes/:id/calcimport", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		var request infra.InfraScopeCalcImportRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			return err
		}
		job, err := ctrl.svc.ScheduleCalcImport(c.Request.Context(), caller, id, request.BlockIDs)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, job)
		return nil
	}))
}

// doImport schedules resource imports.
//
// @Summary Schedule resource imports
// @Tags scopes
// @Accept json
// @Produce json
// @Param id path int true "Scope ID"
// @Param request body infra.InfraScopeDoImportRequest true "Resource imports"
// @Success 200 {object} JobResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /scopes/{id}/doimport [post]
func (ctrl *InfraScopeController) doImport(r gin.IRouter) {
	r.POST("/scopes/:id/doimport", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		var request infra.InfraScopeDoImportRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			return err
		}
		job, err := ctrl.svc.ScheduleDoImport(c.Request.Context(), caller, id, request.ImportResources)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, job)
		return nil
	}))
}

func (ctrl *InfraScopeController) Register(r ProtectedRoutes) {
	ctrl.list(r.Default)
	ctrl.getByID(r.Default)
	ctrl.create(r.Default)
	ctrl.update(r.Default)
	ctrl.delete(r.Default)
	ctrl.deletePreview(r.Default)
	ctrl.calcDiff(r.Workflows)
	ctrl.applyPlanned(r.Apply)
	ctrl.calcImport(r.Workflows)
	ctrl.doImport(r.Workflows)
}
