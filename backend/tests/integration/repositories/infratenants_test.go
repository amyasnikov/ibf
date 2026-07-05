//go:build integration

package repositories

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	domaininfra "github.com/amyasnikov/iacinator/internal/domain/infra"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	domainprovider "github.com/amyasnikov/iacinator/internal/domain/provider"
	"github.com/amyasnikov/iacinator/internal/infra/db"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/tests/integration/helpers"
)

type InfraTenantRepositorySuite struct {
	helpers.DBSuite
	ownerTeamID   int64
	granteeTeamID int64
	infraID       int64
	lockUserID    int64
	lockJobID     int64
}

func (s *InfraTenantRepositorySuite) SetupTest() {
	s.TruncateTables(
		"infra_tenant_locks",
		"dynamic_relations",
		"blocks",
		"block_templates",
		"providers",
		"provider_types",
		"data_files",
		"data_sources",
		"jobs",
		"infra_tenants",
		"infras",
		"team_users",
		"teams",
		"users",
	)
	s.lockUserID = s.createUser("locker")
	s.lockJobID = s.createLockJob()
	s.ownerTeamID = s.createTeam("OWN", "Owner Team")
	s.granteeTeamID = s.createTeam("APP", "App Team")
	s.infraID = s.createInfra(s.ownerTeamID, "core", 3)
}

func (s *InfraTenantRepositorySuite) TestCreateAndGetByID() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraTenantRepository) {
		providerID := s.createProvider(ctx, s.infraID, "aws-main")
		tenant := newTenant(s.infraID, "prod", "prd")
		tenant.DefaultProvider = &domainprovider.Provider{ID: providerID}

		created, err := repo.Create(ctx, &s.granteeTeamID, tenant)
		s.Require().NoError(err)
		_, err = s.Pool.Exec(
			ctx,
			`UPDATE infra_tenants SET state = $1 WHERE id = $2`,
			`{"serial":1}`,
			created.Obj.ID,
		)
		s.Require().NoError(err)

		got, err := repo.GetByID(ctx, created.Obj.ID)
		s.Require().NoError(err)
		s.Equal("prod", got.Obj.Name)
		s.Equal("prd", got.Obj.Deduplicator)
		s.Equal(s.infraID, got.Obj.Infra.ID)
		s.Equal("core", got.Obj.Infra.Name)
		s.Equal("/usr/bin/terraform", got.Obj.Infra.Executable)
		s.Equal(domaininfra.InfraTypeTerraform, got.Obj.Infra.Type)
		s.Equal(3, got.Obj.Infra.DedupLength)
		s.False(got.Obj.Infra.DedupIsSuffix)
		s.Equal(s.granteeTeamID, got.GetLink("GrantedTo").ID)
		s.Equal("APP", got.GetLink("GrantedTo").Name)
		s.Require().NotNil(got.Obj.DefaultProvider)
		s.Equal(providerID, got.Obj.DefaultProvider.ID)
		s.Equal("aws-main", got.Obj.DefaultProvider.Name)
		s.JSONEq(`{"serial":1}`, string(got.Obj.State))
	})
}

func (s *InfraTenantRepositorySuite) TestCreateWithoutGrant() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraTenantRepository) {
		created, err := repo.Create(ctx, nil, newTenant(s.infraID, "prod", "prd"))
		s.Require().NoError(err)

		got, err := repo.GetByID(ctx, created.Obj.ID)
		s.Require().NoError(err)
		s.True(got.GetLink("GrantedTo").IsEmpty())
	})
}

func (s *InfraTenantRepositorySuite) TestGetFullByID() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraTenantRepository) {
		providerID := s.createProvider(ctx, s.infraID, "aws-main")
		tenant := newTenant(s.infraID, "prod", "prd")
		tenant.DefaultProvider = &domainprovider.Provider{ID: providerID}
		created, err := repo.Create(ctx, nil, tenant)
		s.Require().NoError(err)
		_, err = s.Pool.Exec(
			ctx,
			`UPDATE infra_tenants SET state = $1 WHERE id = $2`,
			`{"serial":1}`,
			created.Obj.ID,
		)
		s.Require().NoError(err)
		dataSourceID := s.insertDataSource(ctx)
		templateID := s.insertBlockTemplate(ctx, dataSourceID)
		blockID := s.insertBlock(ctx, created.Obj.ID, templateID)

		full, err := repo.GetFullByID(ctx, created.Obj.ID)
		s.Require().NoError(err)

		s.Equal(created.Obj.ID, full.ID)
		s.Equal("prod", full.Name)
		s.Equal(s.infraID, full.Infra.ID)
		s.Equal("/usr/bin/terraform", full.Infra.Executable)
		s.Equal(domaininfra.InfraTypeTerraform, full.Infra.Type)
		s.Equal(3, full.Infra.DedupLength)
		s.False(full.Infra.DedupIsSuffix)
		s.JSONEq(`{"serial":1}`, string(full.State))
		s.Require().NotNil(full.DefaultProvider)
		s.Equal(providerID, full.DefaultProvider.ID)
		s.Equal("aws-main", full.DefaultProvider.Name)
		s.Equal("hashicorp/aws-main-type", full.DefaultProvider.Type.Link)
		s.Equal("1.0.0", full.DefaultProvider.Type.Version)

		p, err := full.ResolveProvider(providerID)
		s.Require().NoError(err)
		s.Equal("hashicorp/aws-main-type", p.Type.Link)
		s.Equal("1.0.0", p.Type.Version)

		block, err := full.ResolveBlock(blockID)
		s.Require().NoError(err)
		s.Equal("network", block.Name)
		s.Equal(created.Obj.ID, block.Tenant.ID)
		s.Equal("prod", block.Tenant.Name)
		s.Equal(templateID, block.Template.ID)
		s.Equal("modules/network", block.Template.Module.Path)
		s.Empty(block.Template.FormFields)
	})
}

func (s *InfraTenantRepositorySuite) TestListFilterByInfraID() {
	ctx := context.Background()
	otherInfraID := s.createInfra(s.ownerTeamID, "edge", 3)
	s.withRepo(ctx, func(repo repository.InfraTenantRepository) {
		providerID := s.createProvider(ctx, s.infraID, "aws-main")
		tenant := newTenant(s.infraID, "prod", "prd")
		tenant.DefaultProvider = &domainprovider.Provider{ID: providerID}
		_, err := repo.Create(ctx, &s.granteeTeamID, tenant)
		s.Require().NoError(err)
		_, err = s.Pool.Exec(
			ctx,
			`UPDATE infra_tenants SET state = $1 WHERE name = $2`,
			`{"serial":1}`,
			"prod",
		)
		s.Require().NoError(err)
		_, err = repo.Create(ctx, nil, newTenant(s.infraID, "dev", "dev"))
		s.Require().NoError(err)
		_, err = repo.Create(ctx, nil, newTenant(otherInfraID, "other", "oth"))
		s.Require().NoError(err)

		count, err := repo.Count(ctx, repository.WithInfraID(s.infraID))
		s.Require().NoError(err)
		s.Equal(2, count)

		list, err := repo.GetList(
			ctx,
			repository.WithInfraID(s.infraID),
			repository.WithPage(1),
			repository.WithPageSize(10),
		)
		s.Require().NoError(err)
		s.Len(list.Items, 2)
		foundProvider := false
		for _, item := range list.Items {
			s.Equal(s.infraID, item.Obj.Infra.ID)
			s.Empty(item.Obj.State)
			if item.Obj.Name == "prod" {
				s.Require().NotNil(item.Obj.DefaultProvider)
				s.Equal(providerID, item.Obj.DefaultProvider.ID)
				foundProvider = true
			}
		}
		s.True(foundProvider)
	})
}

func (s *InfraTenantRepositorySuite) TestCreateDuplicateNameInSameInfra() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraTenantRepository) {
		_, err := repo.Create(ctx, nil, newTenant(s.infraID, "prod", "prd"))
		s.Require().NoError(err)

		_, err = repo.Create(ctx, nil, newTenant(s.infraID, "prod", "dev"))
		s.Require().Error(err)
		meta.AssertDuplicateFieldError(s.T(), err, "InfraTenant", "Name")
	})
}

func (s *InfraTenantRepositorySuite) TestCreateDuplicateDeduplicatorInSameInfra() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraTenantRepository) {
		_, err := repo.Create(ctx, nil, newTenant(s.infraID, "prod", "prd"))
		s.Require().NoError(err)

		_, err = repo.Create(ctx, nil, newTenant(s.infraID, "dev", "prd"))
		s.Require().Error(err)
		meta.AssertDuplicateFieldError(s.T(), err, "InfraTenant", "Deduplicator")
	})
}

func (s *InfraTenantRepositorySuite) TestUpdateClearsGrant() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraTenantRepository) {
		created, err := repo.Create(ctx, &s.granteeTeamID, newTenant(s.infraID, "prod", "prd"))
		s.Require().NoError(err)

		tenant := created.Obj
		tenant.Infra.ID = s.infraID
		tenant.Name = "renamed"
		err = repo.Update(ctx, nil, tenant)
		s.Require().NoError(err)

		got, err := repo.GetByID(ctx, created.Obj.ID)
		s.Require().NoError(err)
		s.Equal("renamed", got.Obj.Name)
		s.True(got.GetLink("GrantedTo").IsEmpty())
	})
}

func (s *InfraTenantRepositorySuite) TestUpdateFieldMaskClearsGrantOnly() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraTenantRepository) {
		created, err := repo.Create(ctx, &s.granteeTeamID, newTenant(s.infraID, "prod", "prd"))
		s.Require().NoError(err)

		tenant := created.Obj
		tenant.Infra.ID = s.infraID
		tenant.Name = "ignored"
		err = repo.Update(ctx, nil, tenant, repository.InfraTenantFieldGrantedTo)
		s.Require().NoError(err)

		got, err := repo.GetByID(ctx, created.Obj.ID)
		s.Require().NoError(err)
		s.Equal("prod", got.Obj.Name)
		s.True(got.GetLink("GrantedTo").IsEmpty())
	})
}

func (s *InfraTenantRepositorySuite) TestDelete() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraTenantRepository) {
		created, err := repo.Create(ctx, nil, newTenant(s.infraID, "prod", "prd"))
		s.Require().NoError(err)

		err = repo.Delete(ctx, created.Obj.ID)
		s.Require().NoError(err)

		_, err = repo.GetByID(ctx, created.Obj.ID)
		s.Require().True(errors.Is(err, repository.ErrNotFound))
	})
}

func (s *InfraTenantRepositorySuite) TestAcquireTenantLock() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraTenantRepository) {
		created, err := repo.Create(ctx, nil, newTenant(s.infraID, "prod", "prd"))
		s.Require().NoError(err)
		lock := domaininfra.NewTenantLock(
			created.Obj.ID,
			s.lockUserID,
			&s.lockJobID,
			domaininfra.TenantLockReasonApply,
		)

		err = repo.AcquireTenantLock(ctx, lock)
		s.Require().NoError(err)

		var (
			lockedByUserID int64
			reason         string
			expiresAt      time.Time
		)
		err = s.Pool.QueryRow(
			ctx,
			`SELECT locked_by_user_id, reason, expires_at
			 FROM infra_tenant_locks
			 WHERE tenant_id = $1`,
			created.Obj.ID,
		).Scan(&lockedByUserID, &reason, &expiresAt)
		s.Require().NoError(err)
		s.Equal(s.lockUserID, lockedByUserID)
		s.Equal(string(domaininfra.TenantLockReasonApply), reason)
		s.True(expiresAt.After(time.Now().UTC()))

		err = repo.AcquireTenantLock(ctx, lock)
		s.assertEntityLockedError(err)

		activeLock, err := repo.GetTenantLock(ctx, created.Obj.ID)
		s.Require().NoError(err)
		s.Equal(created.Obj.ID, activeLock.TenantID)
		s.Equal(s.lockUserID, activeLock.LockedByUserID)
	})
}

func (s *InfraTenantRepositorySuite) TestAcquireTenantLockDeletesStaleLock() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraTenantRepository) {
		created, err := repo.Create(ctx, nil, newTenant(s.infraID, "prod", "prd"))
		s.Require().NoError(err)
		s.insertTenantLock(ctx, created.Obj.ID, time.Now().UTC().Add(-time.Minute))

		err = repo.AcquireTenantLock(
			ctx,
			domaininfra.NewTenantLock(
				created.Obj.ID,
				s.lockUserID,
				&s.lockJobID,
				domaininfra.TenantLockReasonApply,
			),
		)
		s.Require().NoError(err)

		var count int
		err = s.Pool.QueryRow(
			ctx,
			"SELECT count(*) FROM infra_tenant_locks WHERE tenant_id = $1",
			created.Obj.ID,
		).Scan(&count)
		s.Require().NoError(err)
		s.Equal(1, count)
	})
}

func (s *InfraTenantRepositorySuite) TestGetTenantLockDeletesStaleLock() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraTenantRepository) {
		created, err := repo.Create(ctx, nil, newTenant(s.infraID, "prod", "prd"))
		s.Require().NoError(err)
		s.insertTenantLock(ctx, created.Obj.ID, time.Now().UTC().Add(-time.Minute))

		_, err = repo.GetTenantLock(ctx, created.Obj.ID)
		s.Require().True(errors.Is(err, repository.ErrNotFound))

		var count int
		err = s.Pool.QueryRow(
			ctx,
			"SELECT count(*) FROM infra_tenant_locks WHERE tenant_id = $1",
			created.Obj.ID,
		).Scan(&count)
		s.Require().NoError(err)
		s.Equal(0, count)
	})
}

func (s *InfraTenantRepositorySuite) TestReleaseTenantLock() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraTenantRepository) {
		created, err := repo.Create(ctx, nil, newTenant(s.infraID, "prod", "prd"))
		s.Require().NoError(err)
		lock := domaininfra.NewTenantLock(
			created.Obj.ID,
			s.lockUserID,
			&s.lockJobID,
			domaininfra.TenantLockReasonApply,
		)
		s.Require().NoError(repo.AcquireTenantLock(ctx, lock))

		err = repo.ReleaseTenantLock(ctx, created.Obj.ID)
		s.Require().NoError(err)
		_, err = repo.GetTenantLock(ctx, created.Obj.ID)
		s.Require().True(errors.Is(err, repository.ErrNotFound))

		err = repo.ReleaseTenantLock(ctx, created.Obj.ID)
		s.Require().NoError(err)
	})
}

func (s *InfraTenantRepositorySuite) TestGetDeletePreviewShowsCascadeBlocks() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraTenantRepository) {
		created, err := repo.Create(ctx, nil, newTenant(s.infraID, "prod", "prd"))
		s.Require().NoError(err)
		dataSourceID := s.insertDataSource(ctx)
		templateID := s.insertBlockTemplate(ctx, dataSourceID)
		blockID := s.insertBlock(ctx, created.Obj.ID, templateID)

		preview, err := repo.GetDeletePreview(ctx, created.Obj.ID)
		s.Require().NoError(err)
		s.Equal(0, preview.PreventingDeletion.Total)
		s.Equal(1, preview.CascadeDeleted.Total)
		blocks, ok := previewEntity(preview.CascadeDeleted, meta.EntityTypeBlock)
		s.Require().True(ok)
		s.Equal([]int64{blockID}, previewLinkIDs(blocks))
		s.Equal("network", blocks.Items[0].Name)
	})
}

func (s *InfraTenantRepositorySuite) withRepo(
	ctx context.Context,
	fn func(repo repository.InfraTenantRepository),
) {
	conn, err := s.Pool.Acquire(ctx)
	s.Require().NoError(err)
	defer conn.Release()

	uow := db.NewPgUoW(conn)
	fn(uow.InfraTenantRepo())
}

func (s *InfraTenantRepositorySuite) createUser(username string) int64 {
	row := s.Pool.QueryRow(
		s.Ctx,
		`INSERT INTO users (username, email, password_hash)
		 VALUES ($1, $2, $3)
		 RETURNING id`,
		username,
		username+"@example.com",
		"hash",
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *InfraTenantRepositorySuite) createLockJob() int64 {
	row := s.Pool.QueryRow(
		s.Ctx,
		`INSERT INTO jobs (workflow, status, arguments)
		 VALUES ($1, $2, '{}'::jsonb)
		 RETURNING id`,
		"apply",
		"pending",
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *InfraTenantRepositorySuite) createTeam(shortName, fullName string) int64 {
	row := s.Pool.QueryRow(
		s.Ctx,
		"INSERT INTO teams (short_name, full_name) VALUES ($1, $2) RETURNING id",
		shortName,
		fullName,
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *InfraTenantRepositorySuite) createInfra(teamID int64, name string, dedupLength int) int64 {
	row := s.Pool.QueryRow(
		s.Ctx,
		`INSERT INTO infras (team_id, name, description, executable, type, dedup_is_suffix, dedup_length)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)
		 RETURNING id`,
		teamID,
		name,
		name+" infra",
		"/usr/bin/terraform",
		domaininfra.InfraTypeTerraform,
		false,
		dedupLength,
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *InfraTenantRepositorySuite) createProvider(ctx context.Context, infraID int64, name string) int64 {
	providerTypeID := s.createProviderType(ctx, infraID, name+"-type")
	row := s.Pool.QueryRow(
		ctx,
		`INSERT INTO providers (infra_id, provider_type_id, name, values)
		 VALUES ($1, $2, $3, '{}'::jsonb)
		 RETURNING id`,
		infraID,
		providerTypeID,
		name,
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *InfraTenantRepositorySuite) createProviderType(ctx context.Context, infraID int64, name string) int64 {
	row := s.Pool.QueryRow(
		ctx,
		`INSERT INTO provider_types (infra_id, name, link, version)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id`,
		infraID,
		name,
		"hashicorp/"+name,
		"1.0.0",
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *InfraTenantRepositorySuite) insertDataSource(ctx context.Context) int64 {
	row := s.Pool.QueryRow(
		ctx,
		`INSERT INTO data_sources (team_id, name, type, type_values)
		 VALUES ($1, $2, $3, '{}'::jsonb)
		 RETURNING id`,
		s.ownerTeamID,
		"modules",
		"local",
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *InfraTenantRepositorySuite) insertBlockTemplate(ctx context.Context, dataSourceID int64) int64 {
	row := s.Pool.QueryRow(
		ctx,
		`INSERT INTO block_templates (
			infra_id,
			name,
			validator_type,
			iac_data_source_id,
			iac_path
		)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id`,
		s.infraID,
		"network",
		"",
		dataSourceID,
		"modules/network",
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *InfraTenantRepositorySuite) insertBlock(ctx context.Context, tenantID int64, blockTemplateID int64) int64 {
	row := s.Pool.QueryRow(
		ctx,
		`INSERT INTO blocks (name, tenant_id, block_template_id, values, requires_validation)
		 VALUES ($1, $2, $3, '{}'::jsonb, false)
		 RETURNING id`,
		"network",
		tenantID,
		blockTemplateID,
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *InfraTenantRepositorySuite) insertTenantLock(ctx context.Context, tenantID int64, expiresAt time.Time) {
	_, err := s.Pool.Exec(
		ctx,
		`INSERT INTO infra_tenant_locks (
			tenant_id,
			locked_by_user_id,
			reason,
			expires_at
		)
		VALUES ($1, $2, $3, $4)`,
		tenantID,
		s.lockUserID,
		string(domaininfra.TenantLockReasonApply),
		expiresAt,
	)
	s.Require().NoError(err)
}

func (s *InfraTenantRepositorySuite) assertEntityLockedError(err error) {
	var expected interface {
		ErrorKind() meta.ErrorKind
	}
	s.Require().ErrorAs(err, &expected)
	s.Equal(meta.ErrorKindEntityLocked, expected.ErrorKind())
}

func newTenant(infraID int64, name, deduplicator string) domaininfra.InfraTenant {
	return domaininfra.InfraTenant{
		Infra:        domaininfra.Infra{ID: infraID},
		Name:         name,
		Deduplicator: deduplicator,
	}
}

func TestInfraTenantRepositorySuite(t *testing.T) {
	suite.Run(t, new(InfraTenantRepositorySuite))
}
