package auth

import (
	"time"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"
)

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	UserDTO
}

type UserDTO struct {
	ID             int64       `json:"id"`
	Username       string      `json:"username"`
	Email          string      `json:"email"`
	IsSuperuser    bool        `json:"is_superuser"`
	Teams          []meta.Link `json:"teams,omitempty"`
	IdentitySource string      `json:"identity_source"`
	CreatedAt      time.Time   `json:"created_at"`
	UpdatedAt      time.Time   `json:"updated_at"`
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

type TeamDTO struct {
	ID               int64     `json:"id"`
	ShortName        string    `json:"short_name"`
	FullName         string    `json:"full_name"`
	IdentitySource   string    `json:"identity_source"`
	ExternalID       string    `json:"external_id"`
	AllowCreateInfra bool      `json:"allow_create_infra"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type TeamCreateRequest struct {
	ShortName        string `json:"short_name" binding:"required"`
	FullName         string `json:"full_name"  binding:"required"`
	AllowCreateInfra bool   `json:"allow_create_infra"`
}

type TeamCreateResponse struct {
	ID        int64  `json:"id"`
	ShortName string `json:"short_name"`
}

type TeamUpdateRequest struct {
	ShortName        *string `json:"short_name"`
	FullName         *string `json:"full_name"`
	AllowCreateInfra *bool   `json:"allow_create_infra"`
}

type TeamMembersRequest struct {
	UserIDs []int64 `json:"users" binding:"required,min=1"`
}

type ApiTokenDTO struct {
	ID             int64      `json:"id"`
	Name           string     `json:"name"`
	User           meta.Link  `json:"user"`
	AllowWrite     bool       `json:"allow_write"`
	AllowWorkflows bool       `json:"allow_workflows"`
	AllowApply     bool       `json:"allow_apply"`
	ExpiresAt      *time.Time `json:"expires_at"`
	CreatedAt      time.Time  `json:"created_at"`
}

type ApiTokenCreateRequest struct {
	Name           string     `json:"name"            binding:"required"`
	UserID         *int64     `json:"user_id"`
	AllowWrite     bool       `json:"allow_write"`
	AllowWorkflows bool       `json:"allow_workflows"`
	AllowApply     bool       `json:"allow_apply"`
	ExpiresAt      *time.Time `json:"expires_at"`
}

type ApiTokenCreateResponse struct {
	ApiTokenDTO
	Token string `json:"token"`
}
