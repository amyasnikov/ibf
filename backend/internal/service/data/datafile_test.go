package data

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/amyasnikov/iacinator/internal/api/rest/queryparams"
	"github.com/amyasnikov/iacinator/internal/domain/datasource"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service/authz"
)

var superuserCaller = user.User{ID: 1, Username: "admin", IsSuperuser: true}

func TestDataFileService_List(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	dsID := int64(10)
	createdAt := time.Date(2026, 2, 3, 12, 0, 0, 0, time.UTC)
	updatedAt := createdAt.Add(2 * time.Hour)

	items := []meta.WithMeta[datasource.DataFile]{
		newDataFileMeta(datasource.DataFile{ID: 1, Path: "a.txt", Checksum: "sum-a"}, dsID, createdAt, updatedAt),
		newDataFileMeta(datasource.DataFile{ID: 2, Path: "b.txt", Checksum: "sum-b"}, dsID, createdAt, updatedAt),
	}

	repo := fakeDataFileRepo{
		countFunc: func(ctx context.Context, opts ...repository.QueryOption) (int, error) {
			return len(items), nil
		},
		getListFunc: func(ctx context.Context, opts ...repository.QueryOption) ([]meta.WithMeta[datasource.DataFile], error) {
			return items, nil
		},
	}
	uow := fakeDataFileUoW{dataFileRepo: repo}
	service := NewDataFileService(
		fakeWithDataFileUoW(uow, nil),
		fakeWithDataFileUoW(uow, nil),
		authz.NewAuthorizer(false),
	)

	qset := &queryparams.DataFileQSet{}
	qset.Update(map[string]any{"page": 2, "size": 20})
	res, err := service.List(ctx, superuserCaller, dsID, qset)
	assert.NoError(t, err)
	assert.Equal(t, len(items), res.Total)
	assert.True(t, res.LastPage) // page 2 * size 20 >= total 2
	if assert.Len(t, res.Items, 2) {
		assert.Equal(t, int64(1), res.Items[0].ID)
		assert.Equal(t, "a.txt", res.Items[0].Path)
		assert.Equal(t, "sum-a", res.Items[0].Checksum)
		assert.Equal(t, dsID, res.Items[0].DataSource.ID)
		assert.Equal(t, createdAt, res.Items[0].CreatedAt)
		assert.Equal(t, updatedAt, res.Items[0].UpdatedAt)
	}
}

func TestDataFileService_ListPropagatesError(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := fakeDataFileRepo{
		countFunc: func(ctx context.Context, opts ...repository.QueryOption) (int, error) {
			return 0, errors.New("count failed")
		},
	}
	uow := fakeDataFileUoW{dataFileRepo: repo}
	service := NewDataFileService(
		fakeWithDataFileUoW(uow, nil),
		fakeWithDataFileUoW(uow, nil),
		authz.NewAuthorizer(false),
	)

	qset := &queryparams.DataFileQSet{}
	qset.Update(map[string]any{"page": 1, "size": 10})
	_, err := service.List(ctx, superuserCaller, 1, qset)
	assert.ErrorContains(t, err, "count failed")
}

func TestDataFileService_GetByID(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	dsID := int64(11)
	createdAt := time.Date(2026, 2, 3, 12, 0, 0, 0, time.UTC)
	updatedAt := createdAt.Add(30 * time.Minute)
	data := "payload"
	df := datasource.DataFile{ID: 7, Path: "file.txt", Checksum: "sum"}

	contentsFilled := false
	repo := fakeDataFileRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.DataFile], error) {
			return newDataFileMeta(df, dsID, createdAt, updatedAt), nil
		},
		fillContentsFunc: func(ctx context.Context, file *datasource.DataFile) error {
			contentsFilled = true
			file.Data = []byte(data)
			return nil
		},
	}
	uow := fakeDataFileUoW{dataFileRepo: repo}
	service := NewDataFileService(
		fakeWithDataFileUoW(uow, nil),
		fakeWithDataFileUoW(uow, nil),
		authz.NewAuthorizer(false),
	)

	res, err := service.GetByID(ctx, superuserCaller, df.ID)
	assert.NoError(t, err)
	assert.True(t, contentsFilled)
	assert.Equal(t, df.ID, res.ID)
	assert.Equal(t, df.Path, res.Path)
	assert.Equal(t, df.Checksum, res.Checksum)
	assert.Equal(t, dsID, res.DataSource.ID)
	assert.Equal(t, createdAt, res.CreatedAt)
	assert.Equal(t, updatedAt, res.UpdatedAt)
	assert.Equal(t, data, res.Data)
}

func TestDataFileService_GetByIDPropagatesError(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := fakeDataFileRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.DataFile], error) {
			return meta.WithMeta[datasource.DataFile]{}, errors.New("get failed")
		},
	}
	uow := fakeDataFileUoW{dataFileRepo: repo}
	service := NewDataFileService(
		fakeWithDataFileUoW(uow, nil),
		fakeWithDataFileUoW(uow, nil),
		authz.NewAuthorizer(false),
	)

	_, err := service.GetByID(ctx, superuserCaller, 1)
	assert.ErrorContains(t, err, "get failed")
}

func TestDataFileService_Create(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Date(2026, 2, 3, 12, 0, 0, 0, time.UTC)
	dsID := int64(10)

	var created datasource.DataFile
	var createdDSID int64

	repo := fakeDataFileRepo{
		createFunc: func(ctx context.Context, datasourceId int64, datafile datasource.DataFile) (meta.WithMeta[datasource.DataFile], error) {
			created = datafile
			createdDSID = datasourceId
			datafile.ID = 55
			return meta.NewMeta(datafile, now, now), nil
		},
	}
	dsRepo := fakeDataSourceRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
			return newLocalDataSourceMeta(id, now), nil
		},
	}
	uow := fakeDataFileUoW{dataFileRepo: repo, dataSourceRepo: dsRepo}
	service := NewDataFileService(
		fakeWithDataFileUoW(uow, nil),
		fakeWithDataFileUoW(uow, nil),
		authz.NewAuthorizer(false),
	)

	separator := string(filepath.Separator)
	req := DataFileCreateRequest{
		Path: "dir" + separator + "nested" + separator + ".." + separator + "." + separator + "file.txt",
		Data: "content",
	}
	wantPath := filepath.Join("dir", "file.txt")
	res, err := service.Create(ctx, superuserCaller, dsID, req)
	assert.NoError(t, err)
	assert.Equal(t, int64(55), res.ID)
	assert.Equal(t, wantPath, res.Path)
	assert.Equal(t, created.Checksum, res.Checksum)
	assert.Equal(t, dsID, createdDSID)
	assert.Equal(t, wantPath, created.Path)
	assert.Equal(t, req.Data, string(created.Data))
	assert.NotEmpty(t, created.Checksum)
}

func TestDataFileService_CreateWithValidateContents(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Date(2026, 2, 3, 12, 0, 0, 0, time.UTC)
	dsID := int64(10)

	repo := fakeDataFileRepo{
		createFunc: func(ctx context.Context, datasourceId int64, datafile datasource.DataFile) (meta.WithMeta[datasource.DataFile], error) {
			datafile.ID = 55
			return meta.NewMeta(datafile, now, now), nil
		},
	}
	dsRepo := fakeDataSourceRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
			return newLocalDataSourceMeta(id, now), nil
		},
	}
	uow := fakeDataFileUoW{dataFileRepo: repo, dataSourceRepo: dsRepo}
	service := NewDataFileService(
		fakeWithDataFileUoW(uow, nil),
		fakeWithDataFileUoW(uow, nil),
		authz.NewAuthorizer(false),
	)

	_, err := service.Create(ctx, superuserCaller, dsID, DataFileCreateRequest{
		Path:             "validate.js",
		Data:             "function validate() { return true; }",
		ValidateContents: string(datasource.ContentsValidatorJSValidate),
	})
	assert.NoError(t, err)

	_, err = service.Create(ctx, superuserCaller, dsID, DataFileCreateRequest{
		Path:             "broken.js",
		Data:             "function validate(",
		ValidateContents: string(datasource.ContentsValidatorJSValidate),
	})
	meta.AssertValidationErrorContains(t, err, "invalid javascript")
}

func TestDataFileService_UpdateWithValidateContents(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now()
	dsID := int64(5)

	repo := fakeDataFileRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.DataFile], error) {
			df := datasource.DataFile{ID: id, Path: "validate.js", Data: []byte("old")}
			return newDataFileMeta(df, dsID, now, now), nil
		},
		updateFunc: func(ctx context.Context, datafile datasource.DataFile, fields ...repository.DataFileField) error {
			return nil
		},
	}
	dsRepo := fakeDataSourceRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
			return newLocalDataSourceMeta(id, now), nil
		},
	}
	uow := fakeDataFileUoW{dataFileRepo: repo, dataSourceRepo: dsRepo}
	service := NewDataFileService(
		fakeWithDataFileUoW(uow, nil),
		fakeWithDataFileUoW(uow, nil),
		authz.NewAuthorizer(false),
	)

	newData := "function validate() { return true; }"
	err := service.Update(ctx, superuserCaller, 1, DataFileUpdateRequest{
		Data:             &newData,
		ValidateContents: string(datasource.ContentsValidatorJSValidate),
	})
	assert.NoError(t, err)

	broken := "function validate("
	err = service.Update(ctx, superuserCaller, 1, DataFileUpdateRequest{
		Data:             &broken,
		ValidateContents: string(datasource.ContentsValidatorJSValidate),
	})
	meta.AssertValidationErrorContains(t, err, "invalid javascript")
}

func TestDataFileService_CreateRejectsNonLocalDataSource(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	dsRepo := fakeDataSourceRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
			return newGitDataSourceMeta(id, time.Now()), nil
		},
	}
	uow := fakeDataFileUoW{dataFileRepo: fakeDataFileRepo{}, dataSourceRepo: dsRepo}
	service := NewDataFileService(
		fakeWithDataFileUoW(uow, nil),
		fakeWithDataFileUoW(uow, nil),
		authz.NewAuthorizer(false),
	)

	_, err := service.Create(ctx, superuserCaller, 1, DataFileCreateRequest{Path: "file.txt", Data: "data"})
	meta.AssertValidationErrorContains(t, err, "Data source is not a local data source")
}

func TestDataFileService_Update(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Date(2026, 2, 3, 12, 0, 0, 0, time.UTC)
	dsID := int64(7)

	var updated datasource.DataFile
	var updatedFields []repository.DataFileField
	repo := fakeDataFileRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.DataFile], error) {
			df := datasource.DataFile{ID: id, Path: "old.txt", Data: []byte("old")}
			return newDataFileMeta(df, dsID, now, now), nil
		},
		updateFunc: func(ctx context.Context, datafile datasource.DataFile, fields ...repository.DataFileField) error {
			updated = datafile
			updatedFields = fields
			return nil
		},
	}
	dsRepo := fakeDataSourceRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
			return newLocalDataSourceMeta(id, now), nil
		},
	}
	uow := fakeDataFileUoW{dataFileRepo: repo, dataSourceRepo: dsRepo}
	service := NewDataFileService(
		fakeWithDataFileUoW(uow, nil),
		fakeWithDataFileUoW(uow, nil),
		authz.NewAuthorizer(false),
	)

	separator := string(filepath.Separator)
	newPath := "dir" + separator + "nested" + separator + ".." + separator + "." + separator + "new.txt"
	wantPath := filepath.Join("dir", "new.txt")
	newData := "new"
	err := service.Update(ctx, superuserCaller, 99, DataFileUpdateRequest{Path: &newPath, Data: &newData})
	assert.NoError(t, err)
	assert.Equal(t, int64(99), updated.ID)
	assert.Equal(t, wantPath, updated.Path)
	assert.Equal(t, newData, string(updated.Data))
	assert.NotEmpty(t, updated.Checksum)
	assert.Equal(
		t,
		[]repository.DataFileField{
			repository.DataFileFieldPath,
			repository.DataFileFieldData,
			repository.DataFileFieldChecksum,
		},
		updatedFields,
	)
}

func TestDataFileService_UpdateMissingDataSource(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now()
	repo := fakeDataFileRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.DataFile], error) {
			df := datasource.DataFile{ID: id, Path: "file.txt", Data: []byte("data")}
			return meta.NewMeta(df, now, now), nil
		},
	}
	uow := fakeDataFileUoW{dataFileRepo: repo, dataSourceRepo: fakeDataSourceRepo{}}
	service := NewDataFileService(
		fakeWithDataFileUoW(uow, nil),
		fakeWithDataFileUoW(uow, nil),
		authz.NewAuthorizer(false),
	)

	err := service.Update(ctx, superuserCaller, 1, DataFileUpdateRequest{})
	meta.AssertValidationErrorContains(t, err, "Data source not found")
}

func TestDataFileService_UpdateRejectsNoChanges(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now()
	dsID := int64(5)
	updated := false

	repo := fakeDataFileRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.DataFile], error) {
			df := datasource.DataFile{ID: id, Path: "file.txt", Data: []byte("data")}
			return newDataFileMeta(df, dsID, now, now), nil
		},
		updateFunc: func(ctx context.Context, datafile datasource.DataFile, fields ...repository.DataFileField) error {
			updated = true
			return nil
		},
	}
	dsRepo := fakeDataSourceRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
			return newLocalDataSourceMeta(id, now), nil
		},
	}
	uow := fakeDataFileUoW{dataFileRepo: repo, dataSourceRepo: dsRepo}
	service := NewDataFileService(
		fakeWithDataFileUoW(uow, nil),
		fakeWithDataFileUoW(uow, nil),
		authz.NewAuthorizer(false),
	)

	err := service.Update(ctx, superuserCaller, 1, DataFileUpdateRequest{})
	meta.AssertValidationErrorContains(t, err, "no changes")
	assert.False(t, updated)
}

func TestDataFileService_UpdateRejectsNonLocalDataSource(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now()
	dsID := int64(5)
	updated := false

	repo := fakeDataFileRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.DataFile], error) {
			df := datasource.DataFile{ID: id, Path: "file.txt", Data: []byte("data")}
			return newDataFileMeta(df, dsID, now, now), nil
		},
		updateFunc: func(ctx context.Context, datafile datasource.DataFile, fields ...repository.DataFileField) error {
			updated = true
			return nil
		},
	}
	dsRepo := fakeDataSourceRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
			return newGitDataSourceMeta(id, now), nil
		},
	}
	uow := fakeDataFileUoW{dataFileRepo: repo, dataSourceRepo: dsRepo}
	service := NewDataFileService(
		fakeWithDataFileUoW(uow, nil),
		fakeWithDataFileUoW(uow, nil),
		authz.NewAuthorizer(false),
	)

	err := service.Update(ctx, superuserCaller, 1, DataFileUpdateRequest{})
	meta.AssertValidationErrorContains(t, err, "Data source is not a local data source")
	assert.False(t, updated)
}

func TestDataFileService_Delete(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Date(2026, 2, 3, 12, 0, 0, 0, time.UTC)
	deletedID := int64(0)

	repo := fakeDataFileRepo{
		deleteFunc: func(ctx context.Context, id int64) error {
			deletedID = id
			return nil
		},
	}
	dsRepo := fakeDataSourceRepo{
		getByDataFileIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
			return newLocalDataSourceMeta(3, now), nil
		},
	}
	uow := fakeDataFileUoW{dataFileRepo: repo, dataSourceRepo: dsRepo}
	service := NewDataFileService(
		fakeWithDataFileUoW(uow, nil),
		fakeWithDataFileUoW(uow, nil),
		authz.NewAuthorizer(false),
	)

	err := service.Delete(ctx, superuserCaller, 44)
	assert.NoError(t, err)
	assert.Equal(t, int64(44), deletedID)
}

func TestDataFileService_DeleteRejectsNonLocalDataSource(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	dsRepo := fakeDataSourceRepo{
		getByDataFileIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
			return newGitDataSourceMeta(id, time.Now()), nil
		},
	}
	uow := fakeDataFileUoW{dataFileRepo: fakeDataFileRepo{}, dataSourceRepo: dsRepo}
	service := NewDataFileService(
		fakeWithDataFileUoW(uow, nil),
		fakeWithDataFileUoW(uow, nil),
		authz.NewAuthorizer(false),
	)

	err := service.Delete(ctx, superuserCaller, 3)
	meta.AssertValidationErrorContains(t, err, "Data source is not a local data source")
}

func newDataFileMeta(
	df datasource.DataFile,
	dsID int64,
	createdAt time.Time,
	updatedAt time.Time,
) meta.WithMeta[datasource.DataFile] {
	metaDF := meta.NewMeta(df, createdAt, updatedAt)
	if dsID > 0 {
		metaDF.SetLink("DataSource", meta.Link{ID: dsID})
	}
	return metaDF
}

func newLocalDataSourceMeta(id int64, now time.Time) meta.WithMeta[datasource.GenericDataSource] {
	ds := datasource.GenericDataSource{
		ID:   id,
		Name: "local-source",
		Type: datasource.DataSourceTypeLocal,
	}
	return meta.NewMeta(ds, now, now)
}

func newGitDataSourceMeta(id int64, now time.Time) meta.WithMeta[datasource.GenericDataSource] {
	ds := datasource.GenericDataSource{
		ID:   id,
		Name: "git-source",
		Type: datasource.DataSourceTypeGit,
	}
	return meta.NewMeta(ds, now, now)
}
