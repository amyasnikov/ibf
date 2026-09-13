package db

import (
	"context"
	"encoding/json"

	"github.com/amyasnikov/iacinator/internal/domain/settings"
)

type SettingsRepository struct{ db *connProxy }

func (r *SettingsRepository) Get(ctx context.Context) (settings.Settings, error) {
	var raw []byte
	if err := r.db.getExec().QueryRow(ctx, "SELECT ldap FROM settings WHERE id = TRUE").Scan(&raw); err != nil {
		return settings.Settings{}, err
	}
	var ldapSettings settings.LDAPSettings
	if err := json.Unmarshal(raw, &ldapSettings); err != nil {
		return settings.Settings{}, err
	}
	return settings.Settings{LDAP: ldapSettings}, nil
}

func (r *SettingsRepository) Update(ctx context.Context, value settings.Settings) error {
	raw, err := json.Marshal(value.LDAP)
	if err != nil {
		return err
	}
	_, err = r.db.getExec().Exec(ctx, "UPDATE settings SET ldap = $1 WHERE id = TRUE", raw)
	return err
}
