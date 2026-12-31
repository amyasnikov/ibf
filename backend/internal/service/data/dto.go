package data

import (
	"bytes"
	"context"
	"encoding/json"
	"time"

	"github.com/amyasnikov/ibf/internal/domain/datasource"
	"github.com/amyasnikov/ibf/internal/domain/job"
	"github.com/amyasnikov/ibf/internal/domain/meta"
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

type dataSourceTypeValues map[string]any

func (v *dataSourceTypeValues) UnmarshalJSON(data []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	type plain dataSourceTypeValues
	return decoder.Decode((*plain)(v))
}

type DataSourceCreateRequest struct {
	TeamID     int64                `json:"team"        binding:"required,gt=0"`
	Name       string               `json:"name"        binding:"required"`
	Type       string               `json:"type"        binding:"required"`
	TypeValues dataSourceTypeValues `json:"type_values"`
}

type DataSourceCreateResponse struct {
	ID   int64     `json:"id"`
	Team meta.Link `json:"team"`
	Name string    `json:"name"`
}

type DataSourceUpdateRequest struct {
	Name       *string              `json:"name"`
	TypeValues dataSourceTypeValues `json:"type_values"`
}

type DataSourceBrief struct {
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
	DataSourceBrief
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

type fetchedFile struct {
	id       int64
	path     string
	checksum string
	load     func(context.Context) (datasource.DataFile, error)
}
