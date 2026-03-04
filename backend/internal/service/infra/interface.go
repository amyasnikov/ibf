package infra

import (
	"context"

	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service"
)

type InfraUoW interface {
	service.BaseUoW
	InfraRepo() repository.InfraRepository
}

type WithInfraUoW func(context.Context, func(InfraUoW) error) error
