package auth

import (
	"time"
)

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	UserDTO
}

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
