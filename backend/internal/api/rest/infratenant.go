package rest

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/amyasnikov/iacinator/internal/api/rest/queryparams"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/service/infra"
)

type InfraTenantController struct {
	svc infraTenantService
}

func NewInfraTenantController(svc infraTenantService) *InfraTenantController {
	return &InfraTenantController{svc: svc}
}

// list lists tenants.
//
// @Summary List tenants
// @Tags tenants
// @Produce json
// @Param page query int false "Page number"
// @Param size query int false "Page size"
// @Param q query string false "Search query"
// @Param sort query string false "Sort field"
// @Param infra_id query int false "Infra filter"
// @Param name query string false "Name filter"
// @Success 200 {object} InfraTenantListResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Router /tenants [get]
func (ctrl *InfraTenantController) list(r gin.IRouter) {
	r.GET("/tenants", func(c *gin.Context) {
		var query queryparams.InfraTenantQuery
		if err := c.ShouldBindQuery(&query); err != nil {
			handleError(c, err)
			return
		}
		opts, err := queryparams.ExtractOptions(&query)
		if err != nil {
			handleError(c, err)
			return
		}
		items, err := ctrl.svc.List(c.Request.Context(), opts...)
		if err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, items)
	})
}

// getByID gets a tenant.
//
// @Summary Get tenant
// @Tags tenants
// @Produce json
// @Param id path int true "Tenant ID"
// @Success 200 {object} infra.InfraTenant
// @Failure default {object} ApiError
// @Security CookieAuth
// @Router /tenants/{id} [get]
func (ctrl *InfraTenantController) getByID(r gin.IRouter) {
	r.GET("/tenants/:id", func(c *gin.Context) {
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

// create creates a tenant.
//
// @Summary Create tenant
// @Tags tenants
// @Accept json
// @Produce json
// @Param request body infra.InfraTenantCreateRequest true "Tenant"
// @Success 201 {object} infra.InfraTenantCreateResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Router /tenants [post]
func (ctrl *InfraTenantController) create(r gin.IRouter) {
	r.POST("/tenants", handler(func(c *gin.Context, caller user.User) error {
		var request infra.InfraTenantCreateRequest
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

// update updates a tenant.
//
// @Summary Update tenant
// @Tags tenants
// @Accept json
// @Produce json
// @Param id path int true "Tenant ID"
// @Param request body infra.InfraTenantUpdateRequest true "Tenant patch"
// @Success 200 {object} MessageResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Router /tenants/{id} [patch]
func (ctrl *InfraTenantController) update(r gin.IRouter) {
	r.PATCH("/tenants/:id", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		var request infra.InfraTenantUpdateRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			return err
		}
		if err := ctrl.svc.Update(c.Request.Context(), caller, id, request); err != nil {
			return err
		}
		c.JSON(http.StatusOK, MessageResponse{Message: "tenant updated"})
		return nil
	}))
}

// delete deletes a tenant.
//
// @Summary Delete tenant
// @Tags tenants
// @Param id path int true "Tenant ID"
// @Success 204
// @Failure default {object} ApiError
// @Security CookieAuth
// @Router /tenants/{id} [delete]
func (ctrl *InfraTenantController) delete(r gin.IRouter) {
	r.DELETE("/tenants/:id", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		if err := ctrl.svc.Delete(c.Request.Context(), caller, id); err != nil {
			return err
		}
		c.Status(http.StatusNoContent)
		return nil
	}))
}

// deletePreview previews tenant deletion.
//
// @Summary Preview tenant deletion
// @Tags tenants
// @Produce json
// @Param id path int true "Tenant ID"
// @Success 200 {object} DeletePreviewResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Router /tenants/{id}/delete-preview [get]
func (ctrl *InfraTenantController) deletePreview(r gin.IRouter) {
	r.GET("/tenants/:id/delete-preview", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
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
// @Summary Schedule tenant diff
// @Tags tenants
// @Accept json
// @Produce json
// @Param id path int true "Tenant ID"
// @Param request body infra.InfraTenantApplyRequest false "Block filter"
// @Success 200 {object} JobResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Router /tenants/{id}/calcdiff [post]
func (ctrl *InfraTenantController) calcDiff(r gin.IRouter) {
	r.POST("/tenants/:id/calcdiff", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		var request infra.InfraTenantApplyRequest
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

// applyPlanned schedules a verified tenant apply.
//
// @Summary Schedule planned tenant apply
// @Tags tenants
// @Accept json
// @Produce json
// @Param id path int true "Tenant ID"
// @Param request body infra.InfraTenantApplyPlannedRequest true "Diff job"
// @Success 200 {object} JobResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Router /tenants/{id}/applyplanned [post]
func (ctrl *InfraTenantController) applyPlanned(r gin.IRouter) {
	r.POST("/tenants/:id/applyplanned", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		var request infra.InfraTenantApplyPlannedRequest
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

func (ctrl *InfraTenantController) Register(r gin.IRouter) {
	ctrl.list(r)
	ctrl.getByID(r)
	ctrl.create(r)
	ctrl.update(r)
	ctrl.delete(r)
	ctrl.deletePreview(r)
	ctrl.calcDiff(r)
	ctrl.applyPlanned(r)
}
