package rest

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/amyasnikov/infrabuf/internal/api/rest/queryparams"
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/service/auth"
)

type UserController struct {
	svc userService
}

func NewUserController(svc userService) *UserController {
	return &UserController{svc: svc}
}

// list lists users.
//
// @Summary List users
// @Tags users
// @Produce json
// @Param page query int false "Page number"
// @Param size query int false "Page size"
// @Param q query string false "Search query"
// @Param sort query string false "Sort field"
// @Param username query string false "Username filter"
// @Param email query string false "Email filter"
// @Param is_superuser query bool false "Superuser filter"
// @Success 200 {object} UserListResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /users [get]
func (ctrl *UserController) list(r gin.IRouter) {
	r.GET("/users", handler(func(c *gin.Context, caller user.User) error {
		qset := extractQSet(c, caller, &queryparams.UserQSet{})
		items, err := ctrl.svc.List(c.Request.Context(), qset)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, items)
		return nil
	}))
}

// getMe gets the current authenticated user.
//
// @Summary Get current user
// @Tags users
// @Produce json
// @Success 200 {object} auth.UserDTO
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /users/me [get]
func (ctrl *UserController) getMe(r gin.IRouter) {
	r.GET("/users/me", handler(func(c *gin.Context, caller user.User) error {
		item, err := ctrl.svc.GetByID(c.Request.Context(), caller.ID)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, item)
		return nil
	}))
}

// getByID gets a user.
//
// @Summary Get user
// @Tags users
// @Produce json
// @Param id path int true "User ID"
// @Success 200 {object} auth.UserDTO
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /users/{id} [get]
func (ctrl *UserController) getByID(r gin.IRouter) {
	r.GET("/users/:id", func(c *gin.Context) {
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

// create creates a user.
//
// @Summary Create user
// @Tags users
// @Accept json
// @Produce json
// @Param request body auth.UserCreateRequest true "User"
// @Success 201 {object} auth.UserCreateResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /users [post]
func (ctrl *UserController) create(r gin.IRouter) {
	r.POST("/users", func(c *gin.Context) {
		caller, ok := user.UserFromContext(c.Request.Context())
		if !ok {
			apiErr := newError(meta.ErrorKindAuthentication, "authentication required", nil)
			c.JSON(apiErr.Code, apiErr)
			return
		}
		var request auth.UserCreateRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			handleError(c, err)
			return
		}
		item, err := ctrl.svc.Create(c.Request.Context(), caller, request)
		if err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusCreated, item)
	})
}

// update updates a user.
//
// @Summary Update user
// @Tags users
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Param request body auth.UserUpdateRequest true "User patch"
// @Success 200 {object} MessageResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /users/{id} [patch]
func (ctrl *UserController) update(r gin.IRouter) {
	r.PATCH("/users/:id", func(c *gin.Context) {
		id := extractID(c)
		if id <= 0 {
			return
		}
		caller, ok := user.UserFromContext(c.Request.Context())
		if !ok {
			apiErr := newError(meta.ErrorKindAuthentication, "authentication required", nil)
			c.JSON(apiErr.Code, apiErr)
			return
		}
		var request auth.UserUpdateRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			handleError(c, err)
			return
		}
		err := ctrl.svc.Update(c.Request.Context(), caller, id, request)
		if err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, MessageResponse{Message: "user updated"})
	})
}

// delete deletes a user.
//
// @Summary Delete user
// @Tags users
// @Param id path int true "User ID"
// @Success 204
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /users/{id} [delete]
func (ctrl *UserController) delete(r gin.IRouter) {
	r.DELETE("/users/:id", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		err := ctrl.svc.Delete(c.Request.Context(), caller, id)
		if err != nil {
			return err
		}
		c.Status(http.StatusNoContent)
		return nil
	}))
}

// deletePreview previews user deletion.
//
// @Summary Preview user deletion
// @Tags users
// @Produce json
// @Param id path int true "User ID"
// @Success 200 {object} DeletePreviewResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /users/{id}/delete-preview [get]
func (ctrl *UserController) deletePreview(r gin.IRouter) {
	r.GET("/users/:id/delete-preview", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		preview, err := ctrl.svc.DeletePreview(c.Request.Context(), caller, id)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, preview)
		return nil
	}))
}

func (ctrl *UserController) Register(r gin.IRouter) {
	ctrl.list(r)
	ctrl.getMe(r)
	ctrl.getByID(r)
	ctrl.create(r)
	ctrl.update(r)
	ctrl.delete(r)
	ctrl.deletePreview(r)
}
