package data

import (
	"time"

	"github.com/amyasnikov/iacinator/internal/domain/job"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
)

type SyncArgs struct {
	JobID        int64 `json:"job_id,omitempty"`
	DataSourceID int64 `json:"data_source_id"`
}

func (a SyncArgs) Kind() string {
	return string(job.WorkflowDSSync)
}

func (a *SyncArgs) SetJobID(id int64) {
	a.JobID = id
}

type DataSourceCreateRequest struct {
	Name       string         `json:"name"        binding:"required"`
	Type       string         `json:"type"        binding:"required"`
	TypeValues map[string]any `json:"type_values"`
}

type DataSourceCreateResponse struct {
	ID   int64     `json:"id"`
	Team meta.Link `json:"team"`
	Name string    `json:"name"`
}

type DataSourceUpdateRequest struct {
	Name       *string        `json:"name"`
	TypeValues map[string]any `json:"type_values"`
}

type DataSourceListItem struct {
	ID            int64     `json:"id"`
	Team          meta.Link `json:"team"`
	Name          string    `json:"name"`
	Type          string    `json:"type"`
	Syncable      bool      `json:"syncable"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	DataFileCount int       `json:"data_file_count"`
	LockedByJob   meta.Link `json:"locked_by_job"`
}

type DataSource struct {
	DataSourceListItem
	TypeValues map[string]any `json:"type_values"`
}

type DataFileBrief struct {
	ID         int64     `json:"id"`
	Path       string    `json:"path"`
	Checksum   string    `json:"checksum"`
	DataSource meta.Link `json:"data_source"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type DataFileFull struct {
	DataFileBrief
	Data string `json:"data"`
}

type DataFileCreateRequest struct {
	Path             string `json:"path" binding:"required"`
	Data             string `json:"data" binding:"required"`
	ValidateContents string `json:"validate_contents"`
}

type DataFileCreateResponse struct {
	ID       int64  `json:"id"`
	Path     string `json:"path"`
	Checksum string `json:"checksum"`
}

type DataFileUpdateRequest struct {
	Path             *string `json:"path"`
	Data             *string `json:"data"`
	ValidateContents string  `json:"validate_contents"`
}
