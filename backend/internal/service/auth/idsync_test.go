package auth

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/domain/team"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	portsauth "github.com/amyasnikov/iacinator/internal/ports/auth"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
)

func TestSyncTeamsOmitsSkippedGroups(t *testing.T) {
	t.Parallel()
	repo := fakeTeamRepo{
		getListFunc: func(context.Context, ...repository.QueryOption) ([]meta.WithMeta[team.Team], error) {
			return []meta.WithMeta[team.Team]{{Obj: team.Team{ID: 10, ExternalID: "existing"}}}, nil
		},
		bulkCreateFunc: func(_ context.Context, teams []team.Team) error {
			require.Len(t, teams, 2)
			teams[1].ID = 20
			return nil
		},
	}
	ids, err := syncTeams(context.Background(), portsauth.Identity{
		Source: user.IdentitySourceLDAP,
		Groups: []portsauth.ExternalGroup{
			{ID: "existing", Name: "Existing"},
			{ID: "skipped", Name: "Conflict"},
			{ID: "group-2", Name: "Created"},
		},
	}, repo)
	require.NoError(t, err)
	assert.Equal(t, []int64{10, 20}, ids)
}
