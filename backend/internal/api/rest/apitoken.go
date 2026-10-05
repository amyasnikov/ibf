package rest

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"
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
// Only session-authenticated users can create tokens.
//
// @Summary Create API token
// @Tags apitokens
// @Accept json
// @Produce json
// @Param request body auth.ApiTokenCreateRequest true "Token creation request"
// @Success 200 {object} auth.ApiTokenCreateResponse
// @Failure default {object} ApiError
// @Router /apitokens [post]
func (ctrl *ApiTokenController) create(r gin.IRouter) {
	r.POST("/apitokens", handler(func(c *gin.Context, caller user.User) error {
		if user.AuthMethodFromContext(c.Request.Context()) != user.AuthMethodSession {
			return meta.NewAuthorizationError("API tokens can only be created with a session")
		}
		var request auth.ApiTokenCreateRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			return err
		}
		resp, err := ctrl.svc.Create(c.Request.Context(), caller, request.Name, request.ExpiresAt)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, resp)
		return nil
	}))
}

// list returns the caller's tokens, or all tokens for superusers.
//
// @Summary List API tokens
// @Tags apitokens
// @Produce json
// @Success 200 {array} auth.ApiTokenDTO
// @Failure default {object} ApiError
// @Router /apitokens [get]
func (ctrl *ApiTokenController) list(r gin.IRouter) {
	r.GET("/apitokens", handler(func(c *gin.Context, caller user.User) error {
		tokens, err := ctrl.svc.List(c.Request.Context(), caller)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, tokens)
		return nil
	}))
}

// delete removes an API token. Owner or superuser only.
//
// @Summary Delete API token
// @Tags apitokens
// @Produce json
// @Param id path int true "Token ID"
// @Success 200 {object} MessageResponse
// @Failure default {object} ApiError
// @Router /apitokens/{id} [delete]
func (ctrl *ApiTokenController) delete(r gin.IRouter) {
	r.DELETE("/apitokens/:id", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		if err := ctrl.svc.Delete(c.Request.Context(), caller, id); err != nil {
			return err
		}
		c.JSON(http.StatusOK, MessageResponse{Message: "deleted"})
		return nil
	}))
}

func (ctrl *ApiTokenController) Register(r gin.IRouter) {
	ctrl.create(r)
	ctrl.list(r)
	ctrl.delete(r)
}
