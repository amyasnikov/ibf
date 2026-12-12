package mcp

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/amyasnikov/ibf/internal/api/rest/queryparams"
	"github.com/amyasnikov/ibf/internal/domain/user"
	"github.com/amyasnikov/ibf/internal/service/audit"
	"github.com/amyasnikov/ibf/internal/service/auth"
	"github.com/amyasnikov/ibf/internal/service/block"
	"github.com/amyasnikov/ibf/internal/service/data"
	"github.com/amyasnikov/ibf/internal/service/infra"
	"github.com/amyasnikov/ibf/internal/service/jobs"
	"github.com/amyasnikov/ibf/internal/service/provider"
	"github.com/amyasnikov/ibf/internal/service/savedfilter"
	"github.com/amyasnikov/ibf/internal/service/settings"
)

var templateWriteNotes = []string{
	"form_fields defines module inputs. Use unique names and a type of string, number, boolean, object, array, " +
		"provider, block, or context. Modes are required, optional, and internal. Use [] for an empty form.",
	"Object schema lists scalar subfields. Array item_schema selects a scalar or object type and takes no name, mode, " +
		"or default. A block field takes a block_template ID and a block_accessor. Use the output name directly, " +
		"such as id, and append any nested attributes with dots, as in pool.id.",
	"Provider fields take a provider_type ID and optional provider_alias and inject Terraform provider bindings. " +
		"Validator configuration takes type javascript, a data_source ID, a path, and optional user_context.",
	`For example, send {"name":"listener","iac":{"data_source":1,"path":"modules/listener"},"form_fields":[` +
		`{"name":"pool","type":"block","mode":"required","block_template":2,"block_accessor":"pool.id"},` +
		`{"name":"target","type":"provider","mode":"required","provider_type":3,"provider_alias":"west"},` +
		`{"name":"ports","type":"array","mode":"optional","item_schema":{"type":"number","min":1}}],` +
		`"validator":{"type":"javascript","data_source":1,"path":"validate.js","user_context":{}}}`,
}

var operationNotes = map[string][]string{
	"blocktemplates.create": templateWriteNotes,
	"blocktemplates.update": slices.Concat(templateWriteNotes, []string{
		"Omit form_fields or validator to retain it. Supplying form_fields replaces the array. Set validator to null to clear it.",
	}),
	"teams.list_members": {
		"The MCP response is an object containing an items array, which is empty for a team with no members.",
	},
	"providertypes.create": {
		"Set name and link at creation. Creation automatically schedules schema sync. " +
			"Use providertypes.get and poll jobs.get with locked_by_job.id while the job runs.",
	},
	"providertypes.update": {
		"PATCH supports version and secret_overrides. Creation-only keys name and link are ignored on PATCH. " +
			"A version change automatically schedules schema sync; changing only secret_overrides takes effect immediately.",
	},
	"providertypes.schemasync": {
		"Schedule an explicit refresh or retry. If the provider type is locked, the 409 entity_locked error " +
			"contains extra.job_id. Poll that job with jobs.get.",
	},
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
	"datasources.sync": {"This schedules a background job; poll jobs.get for completion."},
	"jobs.get":         {"Poll this operation to follow asynchronous diff, import, sync, and apply jobs."},
}

func newCatalog(s Services, document openAPIDocument) (*catalog, error) {
	c := &catalog{byID: make(map[string]operation), spec: document}
	c.addUserOperations(s.Users)
	c.addTeamOperations(s.Teams)
	c.addSettingsOperations(s.Settings)
	c.addInfraOperations(s.Infras)
	c.addScopeOperations(s.Scopes)
	c.addBlockOperations(s.Blocks, s.BlockTemplates)
	c.addProviderOperations(s.Providers, s.ProviderTypes)
	c.addProviderSyncOperations(s.ProviderSync)
	c.addDataOperations(s.DataSources, s.DataFiles)
	c.addJobOperations(s.Jobs)
	c.addSavedFilterOperations(s.SavedFilters)
	c.addAuditOperations(s.Audit)
	for i := range c.operations {
		op := &c.operations[i]
		if _, exists := c.byID[op.ID]; exists {
			return nil, fmt.Errorf("duplicate MCP operation %q", op.ID)
		}
		spec, ok := document.Paths[op.Path][strings.ToLower(op.Method)]
		if !ok {
			return nil, fmt.Errorf("MCP operation %s (%s %s) is absent from OpenAPI", op.ID, op.Method, op.Path)
		}
		op.spec, op.Summary = spec, spec.Summary
		c.byID[op.ID] = *op
	}
	return c, nil
}

// add registers an operation whose mutating calls need the write grant, like REST's default route group.
func (c *catalog) add(id, method, path string, execute operationExecutor, keywords ...string) {
	c.addWithGrant(user.GrantWrite, id, method, path, execute, keywords...)
}

func (c *catalog) addWithGrant(
	grant user.Grant,
	id, method, path string,
	execute operationExecutor,
	keywords ...string,
) {
	entity, action, _ := strings.Cut(id, ".")
	c.operations = append(c.operations, operation{
		ID: id, Method: method, Path: path, Entity: entity, Action: action,
		Keywords: keywords, Notes: operationNotes[id], Grant: grant, execute: execute,
	})
}

func (c *catalog) addUserOperations(s *auth.UserService) {
	c.add("users.list", http.MethodGet, "/users",
		list(func() *queryparams.UserQSet { return &queryparams.UserQSet{} }, s.List))
	c.add("users.me", http.MethodGet, "/users/me",
		callerNoInput(func(ctx context.Context, caller user.User) (auth.UserDTO, error) {
			return s.GetByID(ctx, caller.ID)
		}))
	c.add("users.get", http.MethodGet, "/users/{id}", byID(s.GetByID))
	c.add("users.create", http.MethodPost, "/users", withBody(s.Create))
	c.add("users.update", http.MethodPatch, "/users/{id}", update("user updated", s.Update))
	c.add("users.delete", http.MethodDelete, "/users/{id}", remove(s.Delete))
}

func (c *catalog) addTeamOperations(s *auth.TeamService) {
	c.add("teams.list", http.MethodGet, "/teams",
		list(func() *queryparams.TeamQSet { return &queryparams.TeamQSet{} }, s.List))
	c.add("teams.get", http.MethodGet, "/teams/{id}", byID(s.GetByID))
	c.add("teams.create", http.MethodPost, "/teams", withBody(s.Create))
	c.add("teams.update", http.MethodPatch, "/teams/{id}", update("team updated", s.Update))
	c.add("teams.delete", http.MethodDelete, "/teams/{id}", remove(s.Delete))
	c.add("teams.delete_preview", http.MethodGet, "/teams/{id}/delete-preview", callerByID(s.DeletePreview))
	c.add("teams.list_members", http.MethodGet, "/teams/{id}/members", byID(func(
		ctx context.Context, id int64,
	) (map[string]any, error) {
		items, err := s.ListMembers(ctx, id)
		return map[string]any{"items": items}, err
	}))
	c.add("teams.add_members", http.MethodPost, "/teams/{id}/members", update("members added", s.AddMembers))
	c.add("teams.remove_members", http.MethodDelete, "/teams/{id}/members",
		update("members removed", s.RemoveMembers))
}

func (c *catalog) addSettingsOperations(s *settings.SettingsService) {
	c.add("settings.get", http.MethodGet, "/settings", callerNoInput(s.Get))
}

func (c *catalog) addInfraOperations(s *infra.InfraService) {
	c.add("infras.list", http.MethodGet, "/infras",
		list(func() *queryparams.InfraQSet { return &queryparams.InfraQSet{} }, s.List))
	c.add("infras.get", http.MethodGet, "/infras/{id}", byID(s.GetByID))
	c.add("infras.create", http.MethodPost, "/infras", audited(withBody(s.Create)))
	c.add("infras.update", http.MethodPatch, "/infras/{id}", audited(update("infra updated", s.Update)))
	c.add("infras.delete", http.MethodDelete, "/infras/{id}", audited(remove(s.Delete)))
	c.add("infras.delete_preview", http.MethodGet, "/infras/{id}/delete-preview", callerByID(s.DeletePreview))
}

func (c *catalog) addProviderSyncOperations(s *provider.SyncService) {
	const route = "/infras/{id}/providersync"
	c.add("infras.get_provider_sync", http.MethodGet, route, callerByID(s.GetConfig), "providers", "inventory")
	c.add("infras.update_provider_sync", http.MethodPatch, route,
		audited(update("provider sync configuration updated", s.UpdateConfig)), "providers", "inventory")
	c.addWithGrant(user.GrantWorkflows, "infras.sync_providers", http.MethodPost, route,
		audited(withIDAndBody(s.Schedule)), "providers", "inventory")
}

func (c *catalog) addScopeOperations(s *infra.InfraScopeService) {
	c.add("scopes.list", http.MethodGet, "/scopes",
		list(func() *queryparams.InfraScopeQSet { return &queryparams.InfraScopeQSet{} }, s.List))
	c.add("scopes.get", http.MethodGet, "/scopes/{id}", byID(s.GetByID))
	c.add("scopes.create", http.MethodPost, "/scopes", audited(withBody(s.Create)))
	c.add("scopes.update", http.MethodPatch, "/scopes/{id}", audited(update("scope updated", s.Update)))
	c.add("scopes.delete", http.MethodDelete, "/scopes/{id}", audited(remove(s.Delete)))
	c.add("scopes.delete_preview", http.MethodGet, "/scopes/{id}/delete-preview", callerByID(s.DeletePreview))
	c.addWithGrant(user.GrantWorkflows, "scopes.calcdiff", http.MethodPost, "/scopes/{id}/calcdiff",
		withIDAndBody(func(
			ctx context.Context, caller user.User, id int64, r infra.InfraScopeApplyRequest,
		) (jobs.Job, error) {
			return s.ScheduleCalcDiff(ctx, caller, id, r.BlockIDs)
		}), "plan", "terraform", "changes")
	c.addWithGrant(user.GrantApply, "scopes.applyplanned", http.MethodPost, "/scopes/{id}/applyplanned",
		audited(withIDAndBody(func(
			ctx context.Context, caller user.User, id int64, r infra.InfraScopeApplyPlannedRequest,
		) (jobs.Job, error) {
			return s.ScheduleApplyPlanned(ctx, caller, id, r.PlanJobID)
		})), "apply", "deploy", "reviewed plan")
	c.addWithGrant(user.GrantWorkflows, "scopes.calcimport", http.MethodPost, "/scopes/{id}/calcimport",
		withIDAndBody(func(
			ctx context.Context, caller user.User, id int64, r infra.InfraScopeCalcImportRequest,
		) (jobs.Job, error) {
			return s.ScheduleCalcImport(ctx, caller, id, r.BlockIDs)
		}), "import", "existing resources")
	c.addWithGrant(user.GrantWorkflows, "scopes.doimport", http.MethodPost, "/scopes/{id}/doimport",
		audited(withIDAndBody(func(
			ctx context.Context, caller user.User, id int64, r infra.InfraScopeDoImportRequest,
		) (jobs.Job, error) {
			return s.ScheduleDoImport(ctx, caller, id, r.ImportResources)
		})), "import", "existing resources")
}

func (c *catalog) addBlockOperations(s *block.BlockService, templates *block.BlockTemplateService) {
	c.add("blocks.list", http.MethodGet, "/infras/{id}/blocks",
		scopedList(func() *queryparams.BlockQSet { return &queryparams.BlockQSet{} }, s.List))
	c.add("blocks.get", http.MethodGet, "/blocks/{id}", callerByID(s.GetByID))
	c.add("blocks.create", http.MethodPost, "/blocks", audited(withBody(s.Create)))
	c.add("blocks.update", http.MethodPatch, "/blocks/{id}", audited(update("block updated", s.Update)))
	c.add("blocks.delete", http.MethodDelete, "/blocks/{id}", audited(remove(s.Delete)))
	c.add("blocks.delete_preview", http.MethodGet, "/blocks/{id}/delete-preview", callerByID(s.DeletePreview))
	c.add("blocktemplates.list", http.MethodGet, "/infras/{id}/blocktemplates",
		scopedList(func() *queryparams.BlockTemplateQSet { return &queryparams.BlockTemplateQSet{} }, templates.List))
	c.add("blocktemplates.get", http.MethodGet, "/blocktemplates/{id}", callerByID(templates.GetByID))
	c.add(
		"blocktemplates.create",
		http.MethodPost,
		"/infras/{id}/blocktemplates",
		audited(withIDAndBody(templates.Create)),
	)
	c.add("blocktemplates.update", http.MethodPatch, "/blocktemplates/{id}",
		audited(update("block template updated", templates.Update)))
	c.add("blocktemplates.delete", http.MethodDelete, "/blocktemplates/{id}", audited(remove(templates.Delete)))
	c.add("blocktemplates.delete_preview", http.MethodGet, "/blocktemplates/{id}/delete-preview",
		callerByID(templates.DeletePreview))
}

func (c *catalog) addProviderOperations(s *provider.ProviderService, types *provider.ProviderTypeService) {
	c.add("providers.list", http.MethodGet, "/infras/{id}/providers",
		scopedList(func() *queryparams.ProviderQSet { return &queryparams.ProviderQSet{} }, s.List))
	c.add("providers.get", http.MethodGet, "/providers/{id}", callerByID(s.GetByID))
	c.add("providers.create", http.MethodPost, "/infras/{id}/providers", audited(withIDAndBody(s.Create)))
	c.add("providers.update", http.MethodPatch, "/providers/{id}", audited(update("provider updated", s.Update)))
	c.add("providers.delete", http.MethodDelete, "/providers/{id}", audited(remove(s.Delete)))
	c.add("providers.delete_preview", http.MethodGet, "/providers/{id}/delete-preview", callerByID(s.DeletePreview))
	c.add("providertypes.list", http.MethodGet, "/infras/{id}/providertypes",
		scopedList(func() *queryparams.ProviderTypeQSet { return &queryparams.ProviderTypeQSet{} }, types.List))
	c.add("providertypes.get", http.MethodGet, "/providertypes/{id}", callerByID(types.GetByID))
	c.add("providertypes.create", http.MethodPost, "/infras/{id}/providertypes", audited(withIDAndBody(types.Create)))
	c.add("providertypes.update", http.MethodPatch, "/providertypes/{id}",
		audited(update("provider type updated", types.Update)))
	c.add("providertypes.delete", http.MethodDelete, "/providertypes/{id}", audited(remove(types.Delete)))
	c.add("providertypes.delete_preview", http.MethodGet, "/providertypes/{id}/delete-preview",
		callerByID(types.DeletePreview))
	c.addWithGrant(user.GrantWorkflows, "providertypes.schemasync", http.MethodPost,
		"/providertypes/{id}/schemasync", audited(callerByID(types.ScheduleSchemaSync)), "schema", "sync")
}

func (c *catalog) addDataOperations(sources *data.DataSourceService, files *data.DataFileService) {
	c.add("datasources.list", http.MethodGet, "/teams/{id}/datasources",
		scopedList(func() *queryparams.DataSourceQSet { return &queryparams.DataSourceQSet{} }, sources.List))
	c.add("datasources.get", http.MethodGet, "/datasources/{id}", callerByID(sources.GetByID))
	c.add("datasources.create", http.MethodPost, "/teams/{id}/datasources", audited(withIDAndBody(sources.Create)))
	c.add(
		"datasources.update",
		http.MethodPatch,
		"/datasources/{id}",
		audited(update("data source updated", sources.Update)),
	)
	c.add("datasources.delete", http.MethodDelete, "/datasources/{id}", audited(remove(sources.Delete)))
	c.add("datasources.delete_preview", http.MethodGet, "/datasources/{id}/delete-preview",
		callerByID(sources.DeletePreview))
	c.addWithGrant(user.GrantWorkflows, "datasources.sync", http.MethodPost, "/datasources/{id}/sync",
		audited(callerByID(sources.ScheduleSync)), "synchronize", "refresh")
	c.add("files.list", http.MethodGet, "/datasources/{id}/files",
		scopedList(func() *queryparams.DataFileQSet { return &queryparams.DataFileQSet{} }, files.List))
	c.add("files.get", http.MethodGet, "/files/{id}", callerByID(files.GetByID))
	c.add("files.create", http.MethodPost, "/datasources/{id}/files", audited(withIDAndBody(files.Create)))
	c.add("files.update", http.MethodPatch, "/files/{id}", audited(update("data file updated", files.Update)))
	c.add("files.delete", http.MethodDelete, "/files/{id}", audited(remove(files.Delete)))
}

func (c *catalog) addJobOperations(s *jobs.JobService) {
	c.add("jobs.list", http.MethodGet, "/jobs",
		list(func() *queryparams.JobQSet { return &queryparams.JobQSet{} }, s.List))
	c.add("jobs.get", http.MethodGet, "/jobs/{id}", callerByID(s.GetByID))
	c.addWithGrant(user.GrantWorkflows, "jobs.cancel", http.MethodPost, "/jobs/{id}/cancel", cancelJob(s.Cancel))
	c.add("jobs.delete", http.MethodDelete, "/jobs/{id}", remove(s.Delete))
	c.add("jobs.delete_preview", http.MethodGet, "/jobs/{id}/delete-preview", callerByID(s.DeletePreview))
}

func (c *catalog) addSavedFilterOperations(s *savedfilter.Service) {
	c.add("savedfilters.list", http.MethodGet, "/scopes/{id}/savedfilters",
		scopedList(func() *queryparams.SavedFilterQSet { return &queryparams.SavedFilterQSet{} }, s.ListByScope))
	c.add("savedfilters.get", http.MethodGet, "/savedfilters/{id}", callerByID(s.GetByID))
	c.add("savedfilters.create", http.MethodPost, "/savedfilters", withBody(s.Create))
	c.add("savedfilters.update", http.MethodPatch, "/savedfilters/{id}", update("saved filter updated", s.Update))
	c.add("savedfilters.delete", http.MethodDelete, "/savedfilters/{id}", remove(s.Delete))
}

func (c *catalog) addAuditOperations(s *audit.Service) {
	c.add("auditentries.list", http.MethodGet, "/auditentries",
		callerList(func() *queryparams.AuditQSet { return &queryparams.AuditQSet{} }, s.List))
	c.add("auditentries.list_scope", http.MethodGet, "/scopes/{id}/auditentries",
		scopedList(func() *queryparams.ScopeAuditQSet { return &queryparams.ScopeAuditQSet{} }, s.ListByScope))
	c.add("auditentries.list_team", http.MethodGet, "/teams/{id}/auditentries",
		scopedList(func() *queryparams.TeamAuditQSet { return &queryparams.TeamAuditQSet{} }, s.ListByTeam))
	c.add("auditentries.list_user", http.MethodGet, "/users/{id}/auditentries",
		scopedList(func() *queryparams.UserAuditQSet { return &queryparams.UserAuditQSet{} }, s.ListByUser))
	c.add("auditentries.get", http.MethodGet, "/auditentries/{id}", callerByID(s.GetByID))
}
