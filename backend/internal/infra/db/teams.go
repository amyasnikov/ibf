package db

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/domain/team"
)

type TeamRepository struct {
	db *connProxy
}

func (r *TeamRepository) Count(ctx context.Context) (int, error) {
	row := r.db.getExec().QueryRow(ctx, "SELECT COUNT(*) FROM teams")
	var count int
	if err := row.Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

func (r *TeamRepository) GetAllPage(
	ctx context.Context,
	page int,
	pageSize int,
) ([]meta.WithMeta[team.Team], error) {
	rows, err := r.db.getExec().Query(ctx,
		`SELECT id, short_name, full_name, created_at, updated_at
		 FROM teams ORDER BY short_name DESC LIMIT $1 OFFSET $2`,
		pageSize, getPageOffset(page, pageSize),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var teams []meta.WithMeta[team.Team]
	for rows.Next() {
		t, err := scanTeam(rows)
		if err != nil {
			return nil, err
		}
		teams = append(teams, t)
	}
	if teams == nil {
		teams = []meta.WithMeta[team.Team]{}
	}
	return teams, nil
}

func (r *TeamRepository) GetByID(ctx context.Context, id int64) (meta.WithMeta[team.Team], error) {
	row := r.db.getExec().QueryRow(ctx,
		`SELECT id, short_name, full_name, created_at, updated_at
		 FROM teams WHERE id = $1`, id,
	)
	return scanTeam(row)
}

func (r *TeamRepository) Create(
	ctx context.Context,
	t team.Team,
) (meta.WithMeta[team.Team], error) {
	row := r.db.getExec().QueryRow(ctx,
		`INSERT INTO teams (short_name, full_name)
		 VALUES ($1, $2)
		 RETURNING id, created_at, updated_at`,
		t.ShortName, t.FullName,
	)
	var metaTeam meta.WithMeta[team.Team]
	if err := row.Scan(&t.ID, &metaTeam.CreatedAt, &metaTeam.UpdatedAt); err != nil {
		if dupErr := mapTeamDuplicate(err, t); dupErr != nil {
			return metaTeam, dupErr
		}
		return metaTeam, err
	}
	return metaTeam.WithObj(t), nil
}

func (r *TeamRepository) Update(ctx context.Context, t team.Team) error {
	cmdTag, err := r.db.getExec().Exec(ctx,
		`UPDATE teams SET short_name = $2, full_name = $3,
		 updated_at = DEFAULT WHERE id = $1`,
		t.ID, t.ShortName, t.FullName,
	)
	if err != nil {
		if dupErr := mapTeamDuplicate(err, t); dupErr != nil {
			return dupErr
		}
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *TeamRepository) Delete(ctx context.Context, id int64) error {
	cmdTag, err := r.db.getExec().Exec(ctx, "DELETE FROM teams WHERE id = $1", id)
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func scanTeam(row scannable) (meta.WithMeta[team.Team], error) {
	var t team.Team
	var createdAt, updatedAt time.Time
	if err := row.Scan(
		&t.ID, &t.ShortName, &t.FullName,
		&createdAt, &updatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return meta.WithMeta[team.Team]{}, ErrNotFound
		}
		return meta.WithMeta[team.Team]{}, err
	}
	return meta.NewMeta(t, createdAt, updatedAt), nil
}

func mapTeamDuplicate(err error, t team.Team) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		if pgErr.ConstraintName == "teams_short_name_uniq" {
			return meta.NewDuplicateFieldError("Team", map[string]string{"ShortName": t.ShortName})
		}
	}
	return nil
}
