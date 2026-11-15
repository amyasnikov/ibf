package rest

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/amyasnikov/infrabuf/internal/api/rest/queryparams"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
)

type AuditController struct {
	svc auditService
}

func NewAuditController(svc auditService) *AuditController {
	return &AuditController{svc: svc}
}

// list lists audit entries for superusers.
//
// @Summary List audit entries
// @Tags auditentries
// @Produce json
// @Param page query int false "Page number"
// @Param size query int false "Page size"
// @Param id query []int false "Audit entry IDs, repeatable (OR)"
// @Param detail query bool false "Include authorized diff or job arguments with per-entry details_status"
// @Param q query string false "Metadata search"
// @Param sort query string false "Sort field: id or created_at, prefixed with - for descending"
// @Param object_type query []string false "Object entity types, repeatable (OR)"
// @Param object query []string false "Objects as <entity_type>:<id>, e.g. infra:20, repeatable (OR)"
// @Param context_scope query int false "Scope ID the entry context is or belongs to"
// @Param context_infra query int false "Infra ID the entry context is or belongs to"
// @Param context_team query int false "Team ID the entry context is or belongs to"
// @Param context_datasource query int false "Data source ID of the entry context"
// @Param actor query []int false "Actor user IDs, repeatable (OR)"
// @Param action query []string false "Actions: create, update, delete, execute, repeatable (OR)"
// @Param workflow query []string false "Workflow names, repeatable (OR)"
// @Param job query []int false "Job IDs, repeatable (OR)"
// @Param created_after query string false "Created at or after this RFC 3339 timestamp"
// @Param created_before query string false "Created at or before this RFC 3339 timestamp"
// @Success 200 {object} AuditListResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /auditentries [get]
func (ctrl *AuditController) list(r gin.IRouter) {
	r.GET("/auditentries", handler(func(c *gin.Context, caller user.User) error {
		qset := extractQSet(c, caller, &queryparams.AuditQSet{})
		items, err := ctrl.svc.List(c.Request.Context(), caller, qset)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, items)
		return nil
	}))
}

// listByScope lists audit entries for scope consumers and infra owners.
//
// @Summary List scope audit entries
// @Tags auditentries
// @Produce json
// @Param id path int true "Scope ID"
// @Param page query int false "Page number"
// @Param size query int false "Page size"
// @Param id query []int false "Audit entry IDs, repeatable (OR)"
// @Param detail query bool false "Include authorized diff or job arguments with per-entry details_status"
// @Param q query string false "Metadata search"
// @Param sort query string false "Sort field: id or created_at, prefixed with - for descending"
// @Param object_type query []string false "Object entity types, repeatable (OR)"
// @Param object query []string false "Objects as <entity_type>:<id>, e.g. infra:20, repeatable (OR)"
// @Param actor query []int false "Actor user IDs, repeatable (OR)"
// @Param action query []string false "Actions: create, update, delete, execute, repeatable (OR)"
// @Param workflow query []string false "Workflow names, repeatable (OR)"
// @Param job query []int false "Job IDs, repeatable (OR)"
// @Param created_after query string false "Created at or after this RFC 3339 timestamp"
// @Param created_before query string false "Created at or before this RFC 3339 timestamp"
// @Success 200 {object} AuditListResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /scopes/{id}/auditentries [get]
func (ctrl *AuditController) listByScope(r gin.IRouter) {
	r.GET("/scopes/:id/auditentries", handlerWithId(func(c *gin.Context, caller user.User, scopeID int64) error {
		qset := extractQSet(c, caller, &queryparams.ScopeAuditQSet{})
		items, err := ctrl.svc.ListByScope(c.Request.Context(), caller, scopeID, qset)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, items)
		return nil
	}))
}

// listByTeam lists audit entries for team members.
//
// @Summary List team audit entries
// @Tags auditentries
// @Produce json
// @Param id path int true "Team ID"
// @Param page query int false "Page number"
// @Param size query int false "Page size"
// @Param id query []int false "Audit entry IDs, repeatable (OR)"
// @Param detail query bool false "Include authorized diff or job arguments with per-entry details_status"
// @Param q query string false "Metadata search"
// @Param sort query string false "Sort field: id or created_at, prefixed with - for descending"
// @Param object_type query []string false "Object entity types, repeatable (OR)"
// @Param object query []string false "Objects as <entity_type>:<id>, e.g. infra:20, repeatable (OR)"
// @Param context_scope query int false "Scope ID the entry context is or belongs to"
// @Param context_infra query int false "Infra ID the entry context is or belongs to"
// @Param context_datasource query int false "Data source ID of the entry context"
// @Param actor query []int false "Actor user IDs, repeatable (OR)"
// @Param action query []string false "Actions: create, update, delete, execute, repeatable (OR)"
// @Param workflow query []string false "Workflow names, repeatable (OR)"
// @Param job query []int false "Job IDs, repeatable (OR)"
// @Param created_after query string false "Created at or after this RFC 3339 timestamp"
// @Param created_before query string false "Created at or before this RFC 3339 timestamp"
// @Success 200 {object} AuditListResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /teams/{id}/auditentries [get]
func (ctrl *AuditController) listByTeam(r gin.IRouter) {
	r.GET("/teams/:id/auditentries", handlerWithId(func(c *gin.Context, caller user.User, teamID int64) error {
		qset := extractQSet(c, caller, &queryparams.TeamAuditQSet{})
		items, err := ctrl.svc.ListByTeam(c.Request.Context(), caller, teamID, qset)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, items)
		return nil
	}))
}

// listByUser lists audit entries for the user themself and superusers.
//
// @Summary List user audit entries
// @Tags auditentries
// @Produce json
// @Param id path int true "User ID"
// @Param page query int false "Page number"
// @Param size query int false "Page size"
// @Param id query []int false "Audit entry IDs, repeatable (OR)"
// @Param detail query bool false "Include authorized diff or job arguments with per-entry details_status"
// @Param q query string false "Metadata search"
// @Param sort query string false "Sort field: id or created_at, prefixed with - for descending"
// @Param object_type query []string false "Object entity types, repeatable (OR)"
// @Param object query []string false "Objects as <entity_type>:<id>, e.g. infra:20, repeatable (OR)"
// @Param context_scope query int false "Scope ID the entry context is or belongs to"
// @Param context_infra query int false "Infra ID the entry context is or belongs to"
// @Param context_team query int false "Team ID the entry context is or belongs to"
// @Param context_datasource query int false "Data source ID of the entry context"
// @Param action query []string false "Actions: create, update, delete, execute, repeatable (OR)"
// @Param workflow query []string false "Workflow names, repeatable (OR)"
// @Param job query []int false "Job IDs, repeatable (OR)"
// @Param created_after query string false "Created at or after this RFC 3339 timestamp"
// @Param created_before query string false "Created at or before this RFC 3339 timestamp"
// @Success 200 {object} AuditListResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /users/{id}/auditentries [get]
func (ctrl *AuditController) listByUser(r gin.IRouter) {
	r.GET("/users/:id/auditentries", handlerWithId(func(c *gin.Context, caller user.User, userID int64) error {
		qset := extractQSet(c, caller, &queryparams.UserAuditQSet{})
		items, err := ctrl.svc.ListByUser(c.Request.Context(), caller, userID, qset)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, items)
		return nil
	}))
}

// getByID gets an audit entry with its sanitized diff.
//
// @Summary Get audit entry
// @Tags auditentries
// @Produce json
// @Param id path int true "Audit entry ID"
// @Success 200 {object} AuditEntryResponse
// @Failure default {object} ApiError
// @Security CookieAuth
// @Security BearerAuth
// @Router /auditentries/{id} [get]
func (ctrl *AuditController) getByID(r gin.IRouter) {
	r.GET("/auditentries/:id", handlerWithId(func(c *gin.Context, caller user.User, id int64) error {
		item, err := ctrl.svc.GetByID(c.Request.Context(), caller, id)
		if err != nil {
			return err
		}
		c.JSON(http.StatusOK, item)
		return nil
	}))
}

func (ctrl *AuditController) Register(r ProtectedRoutes) {
	ctrl.list(r.Default)
	ctrl.listByScope(r.Default)
	ctrl.listByTeam(r.Default)
	ctrl.listByUser(r.Default)
	ctrl.getByID(r.Default)
}
