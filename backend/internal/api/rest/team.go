package rest

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/amyasnikov/infrabuf/internal/api/rest/queryparams"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/service/auth"
)

type TeamController struct {
	svc teamService
}

func NewTeamController(svc teamService) *TeamController {
	return &TeamController{svc: svc}
}

// list lists teams.
//
// @Summary List teams
// @Tags teams
// @Produce json
// @Param page query int false "Page number"
// @Param size query int false "Page size"
// @Param q query string false "Search query"
// @Param sort query string false "Sort field"
// @Param short_name query string false "Short name filter"
// @Success 200 {object} TeamListResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /teams [get]
func (ctrl *TeamController) list(r gin.IRouter) {
	r.GET("/teams", handler(func(c *gin.Context, caller user.User) error {
		qset := extractQSet(c, caller, &queryparams.TeamQSet{})
		items, err := ctrl.svc.List(c.Request.Context(), qset)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, items)
		return nil
	}))
}

// getByID gets a team.
//
// @Summary Get team
// @Tags teams
// @Produce json
// @Param id path int true "Team ID"
// @Success 200 {object} auth.TeamDTO
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /teams/{id} [get]
func (ctrl *TeamController) getByID(r gin.IRouter) {
	r.GET("/teams/:id", func(c *gin.Context) {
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

// create creates a team.
//
// @Summary Create team
// @Tags teams
// @Accept json
// @Produce json
// @Param request body auth.TeamCreateRequest true "Team"
// @Success 201 {object} auth.TeamCreateResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /teams [post]
func (ctrl *TeamController) create(r gin.IRouter) {
	r.POST("/teams", handler(func(c *gin.Context, caller user.User) error {
		var request auth.TeamCreateRequest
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

// update updates a team.
//
// @Summary Update team
// @Tags teams
// @Accept json
// @Produce json
// @Param id path int true "Team ID"
// @Param request body auth.TeamUpdateRequest true "Team patch"
// @Success 200 {object} MessageResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /teams/{id} [patch]
func (ctrl *TeamController) update(r gin.IRouter) {
	r.PATCH("/teams/:id", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		var request auth.TeamUpdateRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			return err
		}
		err := ctrl.svc.Update(c.Request.Context(), caller, id, request)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, MessageResponse{Message: "team updated"})
		return nil
	}))
}

// delete deletes a team.
//
// @Summary Delete team
// @Tags teams
// @Param id path int true "Team ID"
// @Success 204
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /teams/{id} [delete]
func (ctrl *TeamController) delete(r gin.IRouter) {
	r.DELETE("/teams/:id", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		err := ctrl.svc.Delete(c.Request.Context(), caller, id)
		if err != nil {
			return err
		}
		c.Status(http.StatusNoContent)
		return nil
	}))
}

// deletePreview previews team deletion.
//
// @Summary Preview team deletion
// @Tags teams
// @Produce json
// @Param id path int true "Team ID"
// @Success 200 {object} DeletePreviewResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /teams/{id}/delete-preview [get]
func (ctrl *TeamController) deletePreview(r gin.IRouter) {
	r.GET("/teams/:id/delete-preview", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		preview, err := ctrl.svc.DeletePreview(c.Request.Context(), caller, id)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, preview)
		return nil
	}))
}

// listMembers lists team members.
//
// @Summary List team members
// @Tags teams
// @Produce json
// @Param id path int true "Team ID"
// @Success 200 {array} auth.UserDTO
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /teams/{id}/members [get]
func (ctrl *TeamController) listMembers(r gin.IRouter) {
	r.GET("/teams/:id/members", func(c *gin.Context) {
		id := extractID(c)
		if id <= 0 {
			return
		}
		items, err := ctrl.svc.ListMembers(c.Request.Context(), id)
		if err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, items)
	})
}

// addMembers adds team members.
//
// @Summary Add team members
// @Tags teams
// @Accept json
// @Produce json
// @Param id path int true "Team ID"
// @Param request body auth.TeamMembersRequest true "Members"
// @Success 200 {object} MessageResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /teams/{id}/members [post]
func (ctrl *TeamController) addMembers(r gin.IRouter) {
	r.POST("/teams/:id/members", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		var request auth.TeamMembersRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			return err
		}
		err := ctrl.svc.AddMembers(c.Request.Context(), caller, id, request)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, MessageResponse{Message: "members added"})
		return nil
	}))
}

// removeMembers removes team members.
//
// @Summary Remove team members
// @Tags teams
// @Accept json
// @Param id path int true "Team ID"
// @Param request body auth.TeamMembersRequest true "Members"
// @Success 204
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /teams/{id}/members [delete]
func (ctrl *TeamController) removeMembers(r gin.IRouter) {
	r.DELETE("/teams/:id/members", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		var request auth.TeamMembersRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			return err
		}
		err := ctrl.svc.RemoveMembers(c.Request.Context(), caller, id, request)
		if err != nil {
			return err
		}
		c.Status(http.StatusNoContent)
		return nil
	}))
}

func (ctrl *TeamController) Register(r ProtectedRoutes) {
	ctrl.list(r.Default)
	ctrl.getByID(r.Default)
	ctrl.create(r.Default)
	ctrl.update(r.Default)
	ctrl.delete(r.Default)
	ctrl.deletePreview(r.Default)
	ctrl.listMembers(r.Default)
	ctrl.addMembers(r.Default)
	ctrl.removeMembers(r.Default)
}
