package rest

import (
	_ "embed"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/service"
	"github.com/amyasnikov/iacinator/internal/service/auth"
	"github.com/amyasnikov/iacinator/internal/service/block"
	"github.com/amyasnikov/iacinator/internal/service/data"
	"github.com/amyasnikov/iacinator/internal/service/infra"
	"github.com/amyasnikov/iacinator/internal/service/jobs"
	"github.com/amyasnikov/iacinator/internal/service/provider"
)

//go:embed swagger.json
var OpenAPISpec []byte

type UserListResponse = service.ListContainer[auth.UserDTO]
type TeamListResponse = service.ListContainer[auth.TeamDTO]
type InfraListResponse = service.ListContainer[infra.Infra]
type InfraTenantListResponse = service.ListContainer[infra.InfraTenantListItem]
type JobListResponse = service.ListContainer[jobs.JobListItem]
type DataSourceListResponse = service.ListContainer[data.DataSourceListItem]
type DataFileListResponse = service.ListContainer[data.DataFileBrief]
type ProviderTypeListResponse = service.ListContainer[provider.ProviderTypeListItem]
type ProviderListResponse = service.ListContainer[provider.ProviderListItem]
type BlockTemplateListResponse = service.ListContainer[block.BlockTemplateListItem]
type BlockListResponse = service.ListContainer[block.BlockListItem]
type DeletePreviewResponse = meta.DeletePreview
type JobResponse = jobs.Job
