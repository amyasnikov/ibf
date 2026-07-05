package rest

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/amyasnikov/iacinator/internal/api/rest/queryparams"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/service/auth"
)

type TeamController struct {
	svc teamService
}

func NewTeamController(svc teamService) *TeamController {
	return &TeamController{svc: svc}
}

func (ctrl *TeamController) list(r gin.IRouter) {
	r.GET("/teams", func(c *gin.Context) {
		var query queryparams.TeamQuery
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
		c.JSON(http.StatusOK, gin.H{"message": "team updated"})
		return nil
	}))
}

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
		c.JSON(http.StatusOK, gin.H{"message": "members added"})
		return nil
	}))
}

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

func (ctrl *TeamController) Register(r gin.IRouter) {
	ctrl.list(r)
	ctrl.getByID(r)
	ctrl.create(r)
	ctrl.update(r)
	ctrl.delete(r)
	ctrl.deletePreview(r)
	ctrl.listMembers(r)
	ctrl.addMembers(r)
	ctrl.removeMembers(r)
}
