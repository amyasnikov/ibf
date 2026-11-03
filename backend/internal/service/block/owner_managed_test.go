package block

import (
	"context"
	"testing"

	mapset "github.com/deckarep/golang-set/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amyasnikov/infrabuf/internal/domain/filevalidation"
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
)

func TestBlockServiceValidatesOwnerManagedReferencesAfterValidator(t *testing.T) {
	t.Parallel()
	for name, managed := range map[string]bool{"ordinary": false, "owner_managed": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			blk := validDomainBlockWithParent(30)
			blk.OwnerManaged = managed
			validator, err := filevalidation.NewFileValidator(
				filevalidation.ValidatorTypeJS, meta.Link{ID: 11}, "validate.js",
				[]byte(`function validate(block) { block.values.parent = 31; }`),
				filevalidation.ValidationContext{},
			)
			require.NoError(t, err)
			blk.Template.Validator = validator
			checkedManaged := false
			uow := fakeBlockUoW{
				blockRepo: fakeBlockRepo{
					existWithOptsFunc: func(ctx context.Context, ids mapset.Set[int64], opts ...repository.QueryOption) (mapset.Set[int64], error) {
						spec := repository.NewQuerySpec(opts...)
						if len(spec.Filters) == 1 {
							assert.True(t, ids.Contains(30))
							return ids, nil
						}
						if hasFilter(spec, "block_template_id", int64(10)) {
							assert.True(t, ids.Contains(31))
							return ids, nil
						}
						checkedManaged = true
						assert.Equal(t, []repository.Filter{
							{Field: "scope_id", Op: repository.OpEq, Value: int64(4)},
							{Field: "owner_managed", Op: repository.OpEq, Value: true},
						}, spec.Filters)
						assert.True(t, ids.Contains(31))
						return mapset.NewSet[int64](), nil
					},
					findCircularDependenciesFunc: func(context.Context, int64, int64, mapset.Set[int64]) (mapset.Set[int64], error) {
						return mapset.NewSet[int64](), nil
					},
				},
				providerRepo: fakeProviderRepo{
					existFunc: func(context.Context, mapset.Set[int64]) (mapset.Set[int64], error) {
						return mapset.NewSet[int64](), nil
					},
				},
			}
			err = newBlockService(uow, nil).validate(context.Background(), uow, 3, &blk)
			assert.Equal(t, managed, checkedManaged)
			if managed {
				meta.AssertValidationErrorContains(
					t, err, "$.parent: owner-managed blocks can only depend on owner-managed blocks; block 31 is not",
				)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
