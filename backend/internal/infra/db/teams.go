package db

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/bob/dialect/psql"
	"github.com/stephenafamo/bob/dialect/psql/sm"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/domain/team"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
)

const batchSize = 500

type TeamRepository struct {
	db *connProxy
}

func (r *TeamRepository) Count(ctx context.Context, opts ...repository.QueryOption) (int, error) {
	spec := repository.NewQuerySpec(opts...)
	q := psql.Select(
		sm.Columns(psql.F("count", psql.Raw("*"))),
		sm.From("teams"),
	)
	applyFiltersAndSearch(q, spec, "")
	query, args, err := bob.Build(ctx, q)
	if err != nil {
		return 0, err
	}
	row := r.db.getExec().QueryRow(ctx, query, args...)
	var count int
	if err := row.Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

func (r *TeamRepository) GetList(
	ctx context.Context,
	opts ...repository.QueryOption,
) (repository.PaginatedList[meta.WithMeta[team.Team]], error) {
	spec := repository.NewQuerySpec(opts...)
	q := psql.Select(
		sm.Columns(
			"id",
			"short_name",
			"full_name",
			"identity_source",
			"external_id",
			"allow_create_infra",
			"created_at",
			"updated_at",
		),
		sm.From("teams"),
	)
	applyFiltersAndSearch(q, spec, "")
	applyOrder(q, spec.OrderBy, "short_name", "")
	applyPagination(q, spec.Page, spec.PageSize)
	query, args, err := bob.Build(ctx, q)
	if err != nil {
		return repository.PaginatedList[meta.WithMeta[team.Team]]{}, err
	}
	rows, err := r.db.getExec().Query(ctx, query, args...)
	if err != nil {
		return repository.PaginatedList[meta.WithMeta[team.Team]]{}, err
	}
	defer rows.Close()

	var teams []meta.WithMeta[team.Team]
	for rows.Next() {
		t, err := scanTeam(rows)
		if err != nil {
			return repository.PaginatedList[meta.WithMeta[team.Team]]{}, err
		}
		teams = append(teams, t)
	}
	if teams == nil {
		teams = []meta.WithMeta[team.Team]{}
	}
	return repository.PaginatedList[meta.WithMeta[team.Team]]{
		Page:     spec.Page,
		PageSize: spec.PageSize,
		Items:    teams,
	}, nil
}

func (r *TeamRepository) GetByID(ctx context.Context, id int64) (meta.WithMeta[team.Team], error) {
	row := r.db.getExec().QueryRow(ctx,
		`SELECT id, short_name, full_name, identity_source, external_id, allow_create_infra, created_at, updated_at
		 FROM teams WHERE id = $1`, id,
	)
	return scanTeam(row)
}

func (r *TeamRepository) Create(
	ctx context.Context,
	t team.Team,
) (meta.WithMeta[team.Team], error) {
	row := r.db.getExec().QueryRow(ctx,
		`INSERT INTO teams (short_name, full_name, identity_source, external_id, allow_create_infra)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id, created_at, updated_at`,
		t.ShortName, t.FullName, t.IdentitySource, t.ExternalID, t.AllowCreateInfra,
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

func (r *TeamRepository) Update(ctx context.Context, t team.Team, fields ...repository.TeamField) error {
	if len(fields) == 0 {
		fields = repository.AllTeamUpdateFields
	}
	setSQL, values, err := teamFieldResolver.getSQL(t, fields)
	if err != nil {
		return err
	}
	values = append([]any{t.ID}, values...)
	cmdTag, err := r.db.getExec().Exec(
		ctx,
		fmt.Sprintf("UPDATE teams SET %s, updated_at = DEFAULT WHERE id = $1", setSQL),
		values...,
	)
	if err != nil {
		if dupErr := mapTeamDuplicate(err, t); dupErr != nil {
			return dupErr
		}
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return nil
}

func (r *TeamRepository) GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
	preventingDeletion := []meta.DeletePreviewEntity{}
	if err := appendDeletePreviewEntity(
		ctx,
		r.db,
		&preventingDeletion,
		meta.EntityTypeBlockTemplate,
		`SELECT DISTINCT bt.id, bt.name
		 FROM block_templates bt
		 INNER JOIN data_sources ds
		    ON ds.id = bt.iac_data_source_id
		    OR ds.id = bt.validator_data_source
		 WHERE ds.team_id = $1
		 ORDER BY bt.name, bt.id`,
		id,
	); err != nil {
		return meta.DeletePreviewImpact{}, err
	}

	cascadeDeleted := []meta.DeletePreviewEntity{}
	queries := []struct {
		entity meta.EntityType
		query  string
	}{
		{
			entity: meta.EntityTypeInfra,
			query: `SELECT id, name
			 FROM infras
			 WHERE team_id = $1
			 ORDER BY name, id`,
		},
		{
			entity: meta.EntityTypeInfraScope,
			query: `SELECT it.id, it.name
			 FROM infra_scopes it
			 INNER JOIN infras i ON i.id = it.infra_id
			 WHERE i.team_id = $1
			 ORDER BY it.name, it.id`,
		},
		{
			entity: meta.EntityTypeProviderType,
			query: `SELECT pt.id, pt.name
			 FROM provider_types pt
			 INNER JOIN infras i ON i.id = pt.infra_id
			 WHERE i.team_id = $1
			 ORDER BY pt.name, pt.id`,
		},
		{
			entity: meta.EntityTypeProvider,
			query: `SELECT p.id, p.name
			 FROM providers p
			 INNER JOIN infras i ON i.id = p.infra_id
			 WHERE i.team_id = $1
			 ORDER BY p.name, p.id`,
		},
		{
			entity: meta.EntityTypeBlockTemplate,
			query: `SELECT bt.id, bt.name
			 FROM block_templates bt
			 INNER JOIN infras i ON i.id = bt.infra_id
			 WHERE i.team_id = $1
			 ORDER BY bt.name, bt.id`,
		},
		{
			entity: meta.EntityTypeBlock,
			query: `SELECT b.id, b.name
			 FROM blocks b
			 INNER JOIN infra_scopes it ON it.id = b.scope_id
			 INNER JOIN infras i ON i.id = it.infra_id
			 WHERE i.team_id = $1
			 ORDER BY b.name, b.id`,
		},
		{
			entity: meta.EntityTypeDataSource,
			query: `SELECT id, name
			 FROM data_sources
			 WHERE team_id = $1
			 ORDER BY name, id`,
		},
		{
			entity: meta.EntityTypeDataFile,
			query: `SELECT df.id, df.path
			 FROM data_files df
			 INNER JOIN data_sources ds ON ds.id = df.data_source_id
			 WHERE ds.team_id = $1
			 ORDER BY df.path, df.id`,
		},
	}
	for _, q := range queries {
		if err := appendDeletePreviewEntity(ctx, r.db, &cascadeDeleted, q.entity, q.query, id); err != nil {
			return meta.DeletePreviewImpact{}, err
		}
	}
	return meta.NewDeletePreviewImpact(preventingDeletion, cascadeDeleted), nil
}

func (r *TeamRepository) Delete(ctx context.Context, id int64) error {
	cmdTag, err := r.db.getExec().Exec(ctx, "DELETE FROM teams WHERE id = $1", id)
	if err != nil {
		if deletionBlockedErr := mapDeletionBlocked(err); deletionBlockedErr != nil {
			return deletionBlockedErr
		}
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return nil
}

func (r *TeamRepository) GetMembers(
	ctx context.Context,
	teamID int64,
) ([]meta.WithMeta[user.User], error) {
	rows, err := r.db.getExec().Query(ctx,
		`SELECT u.id, u.username, u.email, u.password_hash, u.is_superuser, u.identity_source, u.created_at, u.updated_at
		 FROM users u
		 JOIN team_users tu ON tu.user_id = u.id
		 WHERE tu.team_id = $1
		 ORDER BY u.username`, teamID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []meta.WithMeta[user.User]
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	if users == nil {
		users = []meta.WithMeta[user.User]{}
	}
	return users, nil
}

func (r *TeamRepository) AddMembers(ctx context.Context, memberships []repository.TeamMembership) error {
	if len(memberships) == 0 {
		return nil
	}
	users, teams := membershipIDs(memberships)
	_, err := r.db.getExec().Exec(ctx, `INSERT INTO team_users (user_id, team_id)
		SELECT user_id, team_id FROM unnest($1::bigint[], $2::bigint[]) membership(user_id, team_id)
		ON CONFLICT DO NOTHING`, users, teams)
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == "23503" {
		return meta.NewEntityValErrorGeneral("TeamUsers", "one or more users or teams not found")
	}
	return err
}

func membershipIDs(memberships []repository.TeamMembership) ([]int64, []int64) {
	users := make([]int64, len(memberships))
	teams := make([]int64, len(memberships))
	for i, membership := range memberships {
		users[i], teams[i] = membership.UserID, membership.TeamID
	}
	return users, teams
}

func (r *TeamRepository) BulkCreate(ctx context.Context, teams []team.Team) error {
	for batch := range slices.Chunk(teams, batchSize) {
		if err := r.createBatch(ctx, batch); err != nil {
			return err
		}
	}
	return nil
}

func (r *TeamRepository) createBatch(ctx context.Context, teams []team.Team) error {
	shortNames, fullNames := make([]string, len(teams)), make([]string, len(teams))
	sources, externalIDs := make([]string, len(teams)), make([]string, len(teams))
	allowCreateInfra := make([]bool, len(teams))
	for i := range teams {
		teams[i].ID = 0
		allowCreateInfra[i] = teams[i].AllowCreateInfra
		shortNames[i], fullNames[i] = teams[i].ShortName, teams[i].FullName
		sources[i], externalIDs[i] = string(teams[i].IdentitySource), teams[i].ExternalID
	}
	rows, err := r.db.getExec().
		Query(ctx, `INSERT INTO teams (short_name, full_name, identity_source, external_id, allow_create_infra)
		SELECT short_name, full_name, identity_source, external_id, allow_create_infra
		FROM unnest($1::text[], $2::text[], $3::text[], $4::text[], $5::boolean[]) WITH ORDINALITY
			AS input(short_name, full_name, identity_source, external_id, allow_create_infra, ordinal)
		ORDER BY ordinal ON CONFLICT DO NOTHING RETURNING id`, shortNames, fullNames, sources, externalIDs, allowCreateInfra)
	if err != nil {
		return err
	}
	insertedIDs, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return err
	}
	// A separate query also sees external identities created concurrently.
	// Empty external identities can only resolve to rows inserted by this batch.
	rows, err = r.db.getExec().Query(ctx, `SELECT input.ordinal, t.id
		FROM unnest($1::text[], $2::text[], $3::text[]) WITH ORDINALITY
			AS input(short_name, identity_source, external_id, ordinal)
		JOIN teams t ON t.identity_source = input.identity_source AND t.external_id = input.external_id
			AND (input.external_id <> '' OR (t.short_name = input.short_name AND t.id = ANY($4::bigint[])))`,
		shortNames, sources, externalIDs, insertedIDs)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var ordinal int
		var id int64
		if err := rows.Scan(&ordinal, &id); err != nil {
			return err
		}
		teams[ordinal-1].ID = id
	}
	return rows.Err()
}

func (r *TeamRepository) RemoveMembers(ctx context.Context, memberships []repository.TeamMembership) error {
	if len(memberships) == 0 {
		return nil
	}
	users, teams := membershipIDs(memberships)
	_, err := r.db.getExec().Exec(ctx, `DELETE FROM team_users existing
		USING unnest($1::bigint[], $2::bigint[]) membership(user_id, team_id)
		WHERE existing.user_id = membership.user_id AND existing.team_id = membership.team_id`, users, teams)
	return err
}

func (r *TeamRepository) GetTeamLinksByUserIDs(
	ctx context.Context,
	userIDs []int64,
) (map[int64][]meta.Link, error) {
	linksByUserID := make(map[int64][]meta.Link, len(userIDs))
	for _, userID := range userIDs {
		linksByUserID[userID] = []meta.Link{}
	}
	if len(userIDs) == 0 {
		return linksByUserID, nil
	}

	rows, err := r.db.getExec().Query(ctx,
		`SELECT tu.user_id, tu.team_id, t.short_name
		 FROM team_users tu
		 JOIN teams t ON tu.team_id = t.id
		 WHERE tu.user_id = ANY($1)
		 ORDER BY tu.user_id, tu.team_id`, userIDs,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var userID int64
		var link meta.Link
		if err := rows.Scan(&userID, &link.ID, &link.Name); err != nil {
			return nil, err
		}
		linksByUserID[userID] = append(linksByUserID[userID], link)
	}
	return linksByUserID, rows.Err()
}

func scanTeam(row scannable) (meta.WithMeta[team.Team], error) {
	var t team.Team
	var createdAt, updatedAt time.Time
	if err := row.Scan(
		&t.ID, &t.ShortName, &t.FullName, &t.IdentitySource, &t.ExternalID, &t.AllowCreateInfra,
		&createdAt, &updatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return meta.WithMeta[team.Team]{}, repository.ErrNotFound
		}
		return meta.WithMeta[team.Team]{}, err
	}
	return meta.NewMeta(t, createdAt, updatedAt), nil
}

func mapTeamDuplicate(err error, t team.Team) error {
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == "23505" {
		if pgErr.ConstraintName == "teams_short_name_uniq" {
			return meta.NewDuplicateFieldError("Team", map[string]string{"ShortName": t.ShortName})
		}
	}
	return nil
}
