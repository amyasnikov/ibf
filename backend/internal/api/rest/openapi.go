package rest

import (
	_ "embed"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/service"
	"github.com/amyasnikov/iacinator/internal/service/auth"
	"github.com/amyasnikov/iacinator/internal/service/block"
	"github.com/amyasnikov/iacinator/internal/service/customfilter"
	"github.com/amyasnikov/iacinator/internal/service/data"
	"github.com/amyasnikov/iacinator/internal/service/infra"
	"github.com/amyasnikov/iacinator/internal/service/jobs"
	"github.com/amyasnikov/iacinator/internal/service/provider"
)

//go:embed swagger.json
var OpenAPISpec []byte

type UserListResponse = service.ListContainer[auth.UserDTO]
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
type CustomFilterListResponse = service.ListContainer[customfilter.CustomFilter]
type DeletePreviewResponse = meta.DeletePreview
type JobResponse = jobs.Job
