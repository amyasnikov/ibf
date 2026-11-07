package rest

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/amyasnikov/infrabuf/internal/api/rest/queryparams"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/service/auth"
)

type ApiTokenController struct {
	svc apiTokenService
}

func NewApiTokenController(svc apiTokenService) *ApiTokenController {
	return &ApiTokenController{svc: svc}
}

// create creates a new API token for the current user.
//
// @Summary Create API token
// @Tags apitokens
// @Accept json
// @Produce json
// @Param request body auth.ApiTokenCreateRequest true "Token creation request"
// @Success 201 {object} auth.ApiTokenCreateResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /apitokens [post]
func (ctrl *ApiTokenController) create(r gin.IRouter) {
	r.POST("/apitokens", handler(func(c *gin.Context, caller user.User) error {
		var request auth.ApiTokenCreateRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			return err
		}
		resp, err := ctrl.svc.Create(c.Request.Context(), caller, request)
		if err != nil {
			return err
		}
		c.JSON(http.StatusCreated, resp)
		return nil
	}))
}

// list returns the caller's tokens, or all tokens for superusers.
//
// @Summary List API tokens
// @Tags apitokens
// @Produce json
// @Param page query int false "Page number"
// @Param size query int false "Page size"
// @Param q query string false "Search query"
// @Param sort query string false "Sort field"
// @Param name query string false "Name filter"
// @Param user query int false "User ID filter"
// @Param mine query bool false "Only tokens owned by the caller"
// @Param allow_write query bool false "Write grant filter"
// @Param allow_workflows query bool false "Workflows grant filter"
// @Param allow_apply query bool false "Apply grant filter"
// @Success 200 {object} ApiTokenListResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /apitokens [get]
func (ctrl *ApiTokenController) list(r gin.IRouter) {
	r.GET("/apitokens", handler(func(c *gin.Context, caller user.User) error {
		qset := extractQSet(c, caller, &queryparams.ApiTokenQSet{})
		tokens, err := ctrl.svc.List(c.Request.Context(), caller, qset)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, tokens)
		return nil
	}))
}

// getByID gets API token metadata. Owner or superuser only.
//
// @Summary Get API token
// @Tags apitokens
// @Produce json
// @Param id path int true "Token ID"
// @Success 200 {object} auth.ApiTokenDTO
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /apitokens/{id} [get]
func (ctrl *ApiTokenController) getByID(r gin.IRouter) {
	r.GET("/apitokens/:id", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		item, err := ctrl.svc.GetByID(c.Request.Context(), caller, id)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, item)
		return nil
	}))
}

// delete removes an API token. Owner or superuser only.
//
// @Summary Delete API token
// @Tags apitokens
// @Produce json
// @Param id path int true "Token ID"
// @Success 204
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /apitokens/{id} [delete]
func (ctrl *ApiTokenController) delete(r gin.IRouter) {
	r.DELETE("/apitokens/:id", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		if err := ctrl.svc.Delete(c.Request.Context(), caller, id); err != nil {
			return err
		}
		c.Status(http.StatusNoContent)
		return nil
	}))
}

func (ctrl *ApiTokenController) Register(r ProtectedRoutes) {
	ctrl.create(r.Default)
	ctrl.list(r.Default)
	ctrl.getByID(r.Default)
	ctrl.delete(r.Default)
}
