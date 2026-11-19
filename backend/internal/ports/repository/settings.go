package repository

import (
	"context"

	"github.com/amyasnikov/ibf/internal/domain/settings"
)

type SettingsRepository interface {
	Get(context.Context) (settings.Settings, error)
	Update(context.Context, settings.Settings) error
}
