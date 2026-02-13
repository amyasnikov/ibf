package crudservice

import (
	"time"
)

type ListContainer[T any] struct {
	Total    int `json:"total"`
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
	Items    []T `json:"items"`
}

type DataSourceCreateRequest struct {
	Name       string         `json:"name"        binding:"required"`
	Type       string         `json:"type"        binding:"required"`
	TypeValues map[string]any `json:"type_values"`
}

type DataSourceCreateResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type DataSourceUpdateRequest struct {
	Name       *string        `json:"name"`
	TypeValues map[string]any `json:"type_values"`
}

type DataSource struct {
	ID            int64          `json:"id"`
	Name          string         `json:"name"`
	Type          string         `json:"type"`
	TypeValues    map[string]any `json:"type_values"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DataFileCount int            `json:"data_file_count"`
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
	Data []byte `json:"data"`
}

type DataFileCreateRequest struct {
	Path string `json:"path" binding:"required"`
	Data []byte `json:"data" binding:"required"`
}

type DataFileCreateResponse struct {
	ID       int64  `json:"id"`
	Path     string `json:"path"`
	Checksum string `json:"checksum"`
}

type DataFileUpdateRequest struct {
	Path *string `json:"path"`
	Data *[]byte `json:"data"`
}

type LogMessage struct {
	Timestamp time.Time      `json:"timestamp"`
	Message   string         `json:"message"`
	Level     string         `json:"level"`
	Extra     map[string]any `json:"extra,omitempty"`
}

type Job struct {
	ID         int64          `json:"id"`
	Workflow   string         `json:"workflow"`
	Status     string         `json:"status"`
	Arguments  map[string]any `json:"arguments"`
	Logs       []LogMessage   `json:"logs"`
	StartedAt  *time.Time     `json:"started_at"`
	FinishedAt *time.Time     `json:"finished_at"`
}

// Auth DTOs

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	UserDTO
}

// User DTOs

type UserDTO struct {
	ID          int64     `json:"id"`
	Username    string    `json:"username"`
	Email       string    `json:"email"`
	IsSuperuser bool      `json:"is_superuser"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type UserCreateRequest struct {
	Username    string `json:"username"     binding:"required"`
	Email       string `json:"email"        binding:"required"`
	Password    string `json:"password"     binding:"required"`
	IsSuperuser bool   `json:"is_superuser"`
}

type UserCreateResponse struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
}

type UserUpdateRequest struct {
	Email       *string `json:"email"`
	Password    *string `json:"password"`
	IsSuperuser *bool   `json:"is_superuser"`
}
