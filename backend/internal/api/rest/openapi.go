package rest

import (
	_ "embed"

	domainaudit "github.com/amyasnikov/infrabuf/internal/domain/audit"
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/service"
	"github.com/amyasnikov/infrabuf/internal/service/audit"
	"github.com/amyasnikov/infrabuf/internal/service/auth"
	"github.com/amyasnikov/infrabuf/internal/service/block"
	"github.com/amyasnikov/infrabuf/internal/service/data"
	"github.com/amyasnikov/infrabuf/internal/service/infra"
	"github.com/amyasnikov/infrabuf/internal/service/jobs"
	"github.com/amyasnikov/infrabuf/internal/service/provider"
	"github.com/amyasnikov/infrabuf/internal/service/savedfilter"
)

//go:embed swagger.json
var OpenAPISpec []byte

type AuditListResponse = service.ListContainer[domainaudit.BriefEntry]
type AuditEntryResponse = audit.Entry

type UserListResponse = service.ListContainer[auth.UserDTO]
type ApiTokenListResponse = service.ListContainer[auth.ApiTokenDTO]
type TeamListResponse = service.ListContainer[auth.TeamDTO]
type InfraListResponse = service.ListContainer[infra.InfraBrief]
type InfraScopeListResponse = service.ListContainer[infra.InfraScopeBrief]
type JobListResponse = service.ListContainer[jobs.JobBrief]
type DataSourceListResponse = service.ListContainer[data.DataSourceBrief]
type DataFileListResponse = service.ListContainer[data.DataFileBrief]
type ProviderTypeListResponse = service.ListContainer[provider.ProviderTypeBrief]
type ProviderListResponse = service.ListContainer[provider.ProviderBrief]
type BlockTemplateListResponse = service.ListContainer[block.BlockTemplateBrief]
type BlockListResponse = service.ListContainer[block.BlockBrief]
type SavedFilterListResponse = service.ListContainer[savedfilter.SavedFilter]
type DeletePreviewResponse = meta.DeletePreview
type JobResponse = jobs.Job
