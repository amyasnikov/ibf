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

type MessageResponse struct {
	Message string `json:"message"`
}

type UserListResponse = service.ListContainer[auth.UserDTO]
type TeamListResponse = service.ListContainer[auth.TeamDTO]
type InfraListResponse = service.ListContainer[infra.Infra]
type InfraTenantListResponse = service.ListContainer[infra.InfraTenant]
type JobListResponse = service.ListContainer[jobs.Job]
type DataSourceListResponse = service.ListContainer[data.DataSource]
type DataFileListResponse = service.ListContainer[data.DataFileBrief]
type ProviderTypeListResponse = service.ListContainer[provider.ProviderType]
type ProviderListResponse = service.ListContainer[provider.Provider]
type BlockTemplateListResponse = service.ListContainer[block.BlockTemplate]
type BlockListResponse = service.ListContainer[block.Block]
type DeletePreviewResponse = meta.DeletePreview
type JobResponse = jobs.Job
