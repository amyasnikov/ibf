package api

import (
	"context"
)

type APIAnswer struct {
	Ok     bool `json:"ok"`
	Status int  `json:"status"`
	Data   any  `json:"data"`
}

type APIClient interface {
	Get(ctx context.Context, path string, queryParams map[string]any) APIAnswer
}
