package data

import (
	"time"
)

type DataSourceCreateRequest struct {
	Name       string         `json:"name"        binding:"required"`
	Type       string         `json:"type"        binding:"required"`
	TypeValues map[string]any `json:"type_values"`
}

type DataSourceCreateResponse struct {
	ID     int64  `json:"id"`
	TeamID int64  `json:"team_id"`
	Name   string `json:"name"`
}

type DataSourceUpdateRequest struct {
	Name       *string        `json:"name"`
	TypeValues map[string]any `json:"type_values"`
}

type DataSource struct {
	ID            int64          `json:"id"`
	TeamID        int64          `json:"team_id,omitempty"`
	Name          string         `json:"name"`
	Type          string         `json:"type"`
	TypeValues    map[string]any `json:"type_values"`
	Syncable      bool           `json:"syncable"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DataFileCount int            `json:"data_file_count"`
	LastSyncJobID *int64         `json:"last_sync_job_id"`
}

type DataFileBrief struct {
	ID           int64     `json:"id"`
	Path         string    `json:"path"`
	Checksum     string    `json:"checksum"`
	IsUsed       bool      `json:"is_used"`
	DataSourceID int64     `json:"data_source_id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type DataFileFull struct {
	DataFileBrief
	Data string `json:"data"`
}

type DataFileCreateRequest struct {
	Path string `json:"path" binding:"required"`
	Data string `json:"data" binding:"required"`
}

type DataFileCreateResponse struct {
	ID       int64  `json:"id"`
	Path     string `json:"path"`
	Checksum string `json:"checksum"`
}

type DataFileUpdateRequest struct {
	Path *string `json:"path"`
	Data *string `json:"data"`
}
