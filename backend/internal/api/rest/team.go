package rest

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/amyasnikov/iacinator/internal/service/auth"
)

type TeamController struct {
	svc TeamService
}

func NewTeamController(svc TeamService) *TeamController {
	return &TeamController{svc: svc}
}

func (ctrl *TeamController) list(r gin.IRouter) {
	r.GET("/teams", func(c *gin.Context) {
		var query pageQuery
		if err := c.ShouldBindQuery(&query); err != nil {
			handleError(c, err)
			return
		}
		items, err := ctrl.svc.List(c.Request.Context(), query.Page, query.Size)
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
	r.POST("/teams", func(c *gin.Context) {
		var request auth.TeamCreateRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			handleError(c, err)
			return
		}
		item, err := ctrl.svc.Create(c.Request.Context(), request)
		if err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusCreated, item)
	})
}

func (ctrl *TeamController) update(r gin.IRouter) {
	r.PATCH("/teams/:id", func(c *gin.Context) {
		id := extractID(c)
		if id <= 0 {
			return
		}
		var request auth.TeamUpdateRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			handleError(c, err)
			return
		}
		err := ctrl.svc.Update(c.Request.Context(), id, request)
		if err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "team updated"})
	})
}

func (ctrl *TeamController) delete(r gin.IRouter) {
	r.DELETE("/teams/:id", func(c *gin.Context) {
		id := extractID(c)
		if id <= 0 {
			return
		}
		err := ctrl.svc.Delete(c.Request.Context(), id)
		if err != nil {
			handleError(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	})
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
	r.POST("/teams/:id/members", func(c *gin.Context) {
		id := extractID(c)
		if id <= 0 {
			return
		}
		var request auth.TeamMembersRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			handleError(c, err)
			return
		}
		err := ctrl.svc.AddMembers(c.Request.Context(), id, request)
		if err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "members added"})
	})
}

func (ctrl *TeamController) removeMembers(r gin.IRouter) {
	r.DELETE("/teams/:id/members", func(c *gin.Context) {
		id := extractID(c)
		if id <= 0 {
			return
		}
		var request auth.TeamMembersRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			handleError(c, err)
			return
		}
		err := ctrl.svc.RemoveMembers(c.Request.Context(), id, request)
		if err != nil {
			handleError(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	})
}

func (ctrl *TeamController) Register(r gin.IRouter) {
	ctrl.list(r)
	ctrl.getByID(r)
	ctrl.create(r)
	ctrl.update(r)
	ctrl.delete(r)
	ctrl.listMembers(r)
	ctrl.addMembers(r)
	ctrl.removeMembers(r)
}
