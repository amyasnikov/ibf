package mcp

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/amyasnikov/infrabuf/internal/api/rest/queryparams"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/service/audit"
	"github.com/amyasnikov/infrabuf/internal/service/auth"
	"github.com/amyasnikov/infrabuf/internal/service/block"
	"github.com/amyasnikov/infrabuf/internal/service/data"
	"github.com/amyasnikov/infrabuf/internal/service/infra"
	"github.com/amyasnikov/infrabuf/internal/service/jobs"
	"github.com/amyasnikov/infrabuf/internal/service/provider"
	"github.com/amyasnikov/infrabuf/internal/service/savedfilter"
	"github.com/amyasnikov/infrabuf/internal/service/settings"
)

var operationNotes = map[string][]string{
	"scopes.calcdiff": {
		"Omit block_ids to diff every block in the scope; provide block_ids to diff only those blocks.",
		"This schedules a background job. Poll jobs.get until it finishes, then inspect its result before applying.",
	},
	"scopes.applyplanned": {
		"plan_job_id must identify the completed diff job whose reviewed plan you intend to apply.",
		"Apply is destructive and can change or destroy real infrastructure. Execute only after the user explicitly approves applying this exact reviewed plan; never substitute a different or unreviewed plan. This schedules a background job.",
	},
	"scopes.calcimport": {
		"block_ids selects the blocks for which existing resources should be discovered; poll the returned job.",
	},
	"scopes.doimport": {
		"Use resource references returned by scopes.calcimport and poll the returned import job.",
	},
	"datasources.sync":         {"This schedules a background job; poll jobs.get for completion."},
	"providertypes.schemasync": {"This schedules a background job; poll jobs.get for completion."},
	"jobs.get":                 {"Poll this operation to follow asynchronous diff, import, sync, and apply jobs."},
}

func newCatalog(s Services) *catalog {
	c := &catalog{byID: make(map[string]operation)}
	c.addUserOperations(s.Users)
	c.addTeamOperations(s.Teams)
	c.addSettingsOperations(s.Settings)
	c.addInfraOperations(s.Infras)
	c.addScopeOperations(s.Scopes)
	c.addBlockOperations(s.Blocks, s.BlockTemplates)
	c.addProviderOperations(s.Providers, s.ProviderTypes)
	c.addDataOperations(s.DataSources, s.DataFiles)
	c.addJobOperations(s.Jobs)
	c.addSavedFilterOperations(s.SavedFilters)
	c.addAuditOperations(s.Audit)
	return c
}

func (c *catalog) add(
	id, method, path, summary string,
	keywords []string,
	execute operationExecutor,
) {
	entity, action, _ := strings.Cut(id, ".")
	op := operation{
		ID: id, Method: method, Path: path, Summary: summary, Entity: entity, Action: action,
		Keywords: keywords, Notes: operationNotes[id], execute: execute,
	}
	if _, exists := c.byID[id]; exists {
		panic(fmt.Sprintf("duplicate MCP operation %q", id))
	}
	c.operations = append(c.operations, op)
	c.byID[id] = op
}

func (c *catalog) addUserOperations(s *auth.UserService) {
	c.add("users.list", http.MethodGet, "/users", "List users", nil,
		list(func() *queryparams.UserQSet { return &queryparams.UserQSet{} }, s.List))
	c.add("users.me", http.MethodGet, "/users/me", "Get current user", nil,
		callerNoInput(func(ctx context.Context, caller user.User) (auth.UserDTO, error) {
			return s.GetByID(ctx, caller.ID)
		}))
	c.add("users.get", http.MethodGet, "/users/{id}", "Get user", nil, byID(s.GetByID))
	c.add("users.create", http.MethodPost, "/users", "Create user", nil, create(s.Create))
	c.add("users.update", http.MethodPatch, "/users/{id}", "Update user", nil,
		update("user updated", s.Update))
	c.add("users.delete", http.MethodDelete, "/users/{id}", "Delete user", nil, remove(s.Delete))
}

func (c *catalog) addTeamOperations(s *auth.TeamService) {
	c.add("teams.list", http.MethodGet, "/teams", "List teams", nil,
		list(func() *queryparams.TeamQSet { return &queryparams.TeamQSet{} }, s.List))
	c.add("teams.get", http.MethodGet, "/teams/{id}", "Get team", nil, byID(s.GetByID))
	c.add("teams.create", http.MethodPost, "/teams", "Create team", nil, create(s.Create))
	c.add("teams.update", http.MethodPatch, "/teams/{id}", "Update team", nil, update("team updated", s.Update))
	c.add("teams.delete", http.MethodDelete, "/teams/{id}", "Delete team", nil, remove(s.Delete))
	c.add("teams.delete_preview", http.MethodGet, "/teams/{id}/delete-preview", "Preview team deletion", nil,
		callerByID(s.DeletePreview))
	c.add("teams.list_members", http.MethodGet, "/teams/{id}/members", "List team members", nil, byID(s.ListMembers))
	c.add("teams.add_members", http.MethodPost, "/teams/{id}/members", "Add team members", nil,
		addMembers(s))
	c.add("teams.remove_members", http.MethodDelete, "/teams/{id}/members", "Remove team members", nil,
		removeMembers(s))
}

func (c *catalog) addSettingsOperations(s *settings.SettingsService) {
	c.add("settings.get", http.MethodGet, "/settings", "Get settings", nil, callerNoInput(s.Get))
	c.add("settings.update", http.MethodPatch, "/settings", "Update settings", nil,
		updateSettings(s))
}

func (c *catalog) addInfraOperations(s *infra.InfraService) {
	c.add("infras.list", http.MethodGet, "/infras", "List infras", nil,
		list(func() *queryparams.InfraQSet { return &queryparams.InfraQSet{} }, s.List))
	c.add("infras.get", http.MethodGet, "/infras/{id}", "Get infra", nil, byID(s.GetByID))
	c.add("infras.create", http.MethodPost, "/infras", "Create infra", nil, create(s.Create))
	c.add("infras.update", http.MethodPatch, "/infras/{id}", "Update infra", nil, update("infra updated", s.Update))
	c.add("infras.delete", http.MethodDelete, "/infras/{id}", "Delete infra", nil, remove(s.Delete))
	c.add("infras.delete_preview", http.MethodGet, "/infras/{id}/delete-preview", "Preview infra deletion", nil,
		callerByID(s.DeletePreview))
}

func (c *catalog) addScopeOperations(s *infra.InfraScopeService) {
	c.add("scopes.list", http.MethodGet, "/scopes", "List scopes", nil,
		list(func() *queryparams.InfraScopeQSet { return &queryparams.InfraScopeQSet{} }, s.List))
	c.add("scopes.get", http.MethodGet, "/scopes/{id}", "Get scope", nil, byID(s.GetByID))
	c.add("scopes.create", http.MethodPost, "/scopes", "Create scope", nil, create(s.Create))
	c.add("scopes.update", http.MethodPatch, "/scopes/{id}", "Update scope", nil, update("scope updated", s.Update))
	c.add("scopes.delete", http.MethodDelete, "/scopes/{id}", "Delete scope", nil, remove(s.Delete))
	c.add("scopes.delete_preview", http.MethodGet, "/scopes/{id}/delete-preview", "Preview scope deletion", nil,
		callerByID(s.DeletePreview))
	c.add("scopes.calcdiff", http.MethodPost, "/scopes/{id}/calcdiff", "Schedule scope diff",
		[]string{"plan", "terraform", "changes"}, calcDiff(s))
	c.add("scopes.applyplanned", http.MethodPost, "/scopes/{id}/applyplanned", "Schedule planned scope apply",
		[]string{"apply", "deploy", "reviewed plan"}, applyPlanned(s))
	c.add("scopes.calcimport", http.MethodPost, "/scopes/{id}/calcimport", "Schedule import resource discovery",
		[]string{"import", "existing resources"}, calcImport(s))
	c.add("scopes.doimport", http.MethodPost, "/scopes/{id}/doimport", "Schedule resource imports",
		[]string{"import", "existing resources"}, doImport(s))
}

func (c *catalog) addBlockOperations(s *block.BlockService, templates *block.BlockTemplateService) {
	c.add("blocks.list", http.MethodGet, "/infras/{id}/blocks", "List blocks", nil,
		scopedList(func() *queryparams.BlockQSet { return &queryparams.BlockQSet{} }, s.List))
	c.add("blocks.get", http.MethodGet, "/blocks/{id}", "Get block", nil, callerByID(s.GetByID))
	c.add("blocks.create", http.MethodPost, "/blocks", "Create block", nil, create(s.Create))
	c.add("blocks.update", http.MethodPatch, "/blocks/{id}", "Update block", nil, update("block updated", s.Update))
	c.add("blocks.delete", http.MethodDelete, "/blocks/{id}", "Delete block", nil, remove(s.Delete))
	c.add("blocks.delete_preview", http.MethodGet, "/blocks/{id}/delete-preview", "Preview block deletion", nil,
		callerByID(s.DeletePreview))
	c.add("blocktemplates.list", http.MethodGet, "/infras/{id}/blocktemplates", "List block templates", nil,
		scopedList(func() *queryparams.BlockTemplateQSet { return &queryparams.BlockTemplateQSet{} }, templates.List))
	c.add("blocktemplates.get", http.MethodGet, "/blocktemplates/{id}", "Get block template", nil,
		callerByID(templates.GetByID))
	c.add("blocktemplates.create", http.MethodPost, "/infras/{id}/blocktemplates", "Create block template", nil,
		scopedCreate(templates.Create))
	c.add("blocktemplates.update", http.MethodPatch, "/blocktemplates/{id}", "Update block template", nil,
		update("block template updated", templates.Update))
	c.add("blocktemplates.delete", http.MethodDelete, "/blocktemplates/{id}", "Delete block template", nil,
		remove(templates.Delete))
	c.add("blocktemplates.delete_preview", http.MethodGet, "/blocktemplates/{id}/delete-preview",
		"Preview block template deletion", nil, callerByID(templates.DeletePreview))
}

func (c *catalog) addProviderOperations(s *provider.ProviderService, types *provider.ProviderTypeService) {
	c.add("providers.list", http.MethodGet, "/infras/{id}/providers", "List providers", nil,
		scopedList(func() *queryparams.ProviderQSet { return &queryparams.ProviderQSet{} }, s.List))
	c.add("providers.get", http.MethodGet, "/providers/{id}", "Get provider", nil, callerByID(s.GetByID))
	c.add("providers.create", http.MethodPost, "/infras/{id}/providers", "Create provider", nil, scopedCreate(s.Create))
	c.add("providers.update", http.MethodPatch, "/providers/{id}", "Update provider", nil,
		update("provider updated", s.Update))
	c.add("providers.delete", http.MethodDelete, "/providers/{id}", "Delete provider", nil, remove(s.Delete))
	c.add("providers.delete_preview", http.MethodGet, "/providers/{id}/delete-preview", "Preview provider deletion",
		nil, callerByID(s.DeletePreview))
	c.add("providertypes.list", http.MethodGet, "/infras/{id}/providertypes", "List provider types", nil,
		scopedList(func() *queryparams.ProviderTypeQSet { return &queryparams.ProviderTypeQSet{} }, types.List))
	c.add("providertypes.get", http.MethodGet, "/providertypes/{id}", "Get provider type", nil,
		callerByID(types.GetByID))
	c.add("providertypes.create", http.MethodPost, "/infras/{id}/providertypes", "Create provider type", nil,
		scopedCreate(types.Create))
	c.add("providertypes.update", http.MethodPatch, "/providertypes/{id}", "Update provider type", nil,
		update("provider type updated", types.Update))
	c.add("providertypes.delete", http.MethodDelete, "/providertypes/{id}", "Delete provider type", nil,
		remove(types.Delete))
	c.add("providertypes.delete_preview", http.MethodGet, "/providertypes/{id}/delete-preview",
		"Preview provider type deletion", nil, callerByID(types.DeletePreview))
	c.add("providertypes.schemasync", http.MethodPost, "/providertypes/{id}/schemasync",
		"Schedule provider type schema sync", []string{"schema", "sync"}, callerByID(types.ScheduleSchemaSync))
}

func (c *catalog) addDataOperations(sources *data.DataSourceService, files *data.DataFileService) {
	c.add("datasources.list", http.MethodGet, "/teams/{id}/datasources", "List data sources", nil,
		scopedList(func() *queryparams.DataSourceQSet { return &queryparams.DataSourceQSet{} }, sources.List))
	c.add("datasources.get", http.MethodGet, "/datasources/{id}", "Get data source", nil, callerByID(sources.GetByID))
	c.add("datasources.create", http.MethodPost, "/teams/{id}/datasources", "Create data source", nil,
		scopedCreate(sources.Create))
	c.add("datasources.update", http.MethodPatch, "/datasources/{id}", "Update data source", nil,
		update("data source updated", sources.Update))
	c.add(
		"datasources.delete",
		http.MethodDelete,
		"/datasources/{id}",
		"Delete data source",
		nil,
		remove(sources.Delete),
	)
	c.add("datasources.delete_preview", http.MethodGet, "/datasources/{id}/delete-preview",
		"Preview data source deletion", nil, callerByID(sources.DeletePreview))
	c.add("datasources.sync", http.MethodPost, "/datasources/{id}/sync", "Schedule data source sync",
		[]string{"synchronize", "refresh"}, callerByID(sources.ScheduleSync))
	c.add("files.list", http.MethodGet, "/datasources/{id}/files", "List data files", nil,
		scopedList(func() *queryparams.DataFileQSet { return &queryparams.DataFileQSet{} }, files.List))
	c.add("files.get", http.MethodGet, "/files/{id}", "Get data file", nil, callerByID(files.GetByID))
	c.add(
		"files.create",
		http.MethodPost,
		"/datasources/{id}/files",
		"Create data file",
		nil,
		scopedCreate(files.Create),
	)
	c.add("files.update", http.MethodPatch, "/files/{id}", "Update data file", nil,
		update("data file updated", files.Update))
	c.add("files.delete", http.MethodDelete, "/files/{id}", "Delete data file", nil, remove(files.Delete))
}

func (c *catalog) addJobOperations(s *jobs.JobService) {
	c.add("jobs.list", http.MethodGet, "/jobs", "List jobs", nil,
		list(func() *queryparams.JobQSet { return &queryparams.JobQSet{} }, s.List))
	c.add("jobs.get", http.MethodGet, "/jobs/{id}", "Get job", nil, callerByID(s.GetByID))
	c.add("jobs.cancel", http.MethodPost, "/jobs/{id}/cancel", "Cancel job", nil, cancelJob(s))
	c.add("jobs.delete", http.MethodDelete, "/jobs/{id}", "Delete job", nil, remove(s.Delete))
	c.add("jobs.delete_preview", http.MethodGet, "/jobs/{id}/delete-preview", "Preview job deletion", nil,
		callerByID(s.DeletePreview))
}

func (c *catalog) addSavedFilterOperations(s *savedfilter.Service) {
	c.add("savedfilters.list", http.MethodGet, "/scopes/{id}/savedfilters", "List saved filters by scope", nil,
		scopedList(func() *queryparams.SavedFilterQSet { return &queryparams.SavedFilterQSet{} }, s.ListByScope))
	c.add("savedfilters.get", http.MethodGet, "/savedfilters/{id}", "Get saved filter", nil, callerByID(s.GetByID))
	c.add("savedfilters.create", http.MethodPost, "/savedfilters", "Create saved filter", nil, create(s.Create))
	c.add("savedfilters.update", http.MethodPatch, "/savedfilters/{id}", "Update saved filter", nil,
		update("saved filter updated", s.Update))
	c.add("savedfilters.delete", http.MethodDelete, "/savedfilters/{id}", "Delete saved filter", nil, remove(s.Delete))
}

func (c *catalog) addAuditOperations(s *audit.Service) {
	c.add("auditentries.list", http.MethodGet, "/auditentries", "List audit entries", nil,
		callerList(func() *queryparams.AuditQSet { return &queryparams.AuditQSet{} }, s.List))
	c.add("auditentries.list_scope", http.MethodGet, "/scopes/{id}/auditentries", "List scope audit entries", nil,
		scopedList(func() *queryparams.ScopeAuditQSet { return &queryparams.ScopeAuditQSet{} }, s.ListByScope))
	c.add("auditentries.list_team", http.MethodGet, "/teams/{id}/auditentries", "List team audit entries", nil,
		scopedList(func() *queryparams.TeamAuditQSet { return &queryparams.TeamAuditQSet{} }, s.ListByTeam))
	c.add("auditentries.get", http.MethodGet, "/auditentries/{id}", "Get audit entry", nil, callerByID(s.GetByID))
}
