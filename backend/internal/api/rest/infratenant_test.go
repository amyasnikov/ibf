package rest

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service"
	infsvc "github.com/amyasnikov/iacinator/internal/service/infra"
	"github.com/amyasnikov/iacinator/internal/service/jobs"
)

func TestInfraTenantControllerApplyRejectsInvalidBlockIDs(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	NewInfraTenantController(fakeInfraTenantService{}).Register(r)
	req := httptest.NewRequest(
		http.MethodPost,
		"/tenants/30/apply",
		strings.NewReader(`{"block_ids":[0]}`),
	)
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(user.ContextWithUser(req.Context(), user.User{ID: 1}))
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	var body map[string]any
	assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Equal(t, string(ErrorKindMalformed), body["category"])
}

func TestInfraTenantControllerCalcDiffPreservesEmptyBlockIDs(t *testing.T) {
	gin.SetMode(gin.TestMode)

	var gotBlockIDs []int64
	r := gin.New()
	NewInfraTenantController(fakeInfraTenantService{
		scheduleCalcDiffFunc: func(
			ctx context.Context,
			caller user.User,
			id int64,
			blockIDs []int64,
		) (jobs.Job, error) {
			gotBlockIDs = blockIDs
			return jobs.Job{ID: 7, Workflow: "calc_diff", Status: "pending"}, nil
		},
	}).Register(r)
	req := httptest.NewRequest(
		http.MethodPost,
		"/tenants/30/calcdiff",
		strings.NewReader(`{"block_ids":[]}`),
	)
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(user.ContextWithUser(req.Context(), user.User{ID: 1}))
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.NotNil(t, gotBlockIDs)
	assert.Empty(t, gotBlockIDs)
}

type fakeInfraTenantService struct {
	scheduleCalcDiffFunc func(
		ctx context.Context,
		caller user.User,
		id int64,
		blockIDs []int64,
	) (jobs.Job, error)
}

func (f fakeInfraTenantService) List(
	ctx context.Context,
	opts ...repository.QueryOption,
) (service.ListContainer[infsvc.InfraTenant], error) {
	panic("List not implemented")
}

func (f fakeInfraTenantService) GetByID(ctx context.Context, id int64) (infsvc.InfraTenant, error) {
	panic("GetByID not implemented")
}

func (f fakeInfraTenantService) Create(
	ctx context.Context,
	caller user.User,
	request infsvc.InfraTenantCreateRequest,
) (infsvc.InfraTenantCreateResponse, error) {
	panic("Create not implemented")
}

func (f fakeInfraTenantService) Update(
	ctx context.Context,
	caller user.User,
	id int64,
	request infsvc.InfraTenantUpdateRequest,
) error {
	panic("Update not implemented")
}

func (f fakeInfraTenantService) Delete(ctx context.Context, caller user.User, id int64) error {
	panic("Delete not implemented")
}

func (f fakeInfraTenantService) DeletePreview(
	ctx context.Context,
	caller user.User,
	id int64,
) (meta.DeletePreview, error) {
	panic("DeletePreview not implemented")
}

func (f fakeInfraTenantService) ScheduleCalcDiff(
	ctx context.Context,
	caller user.User,
	id int64,
	blockIDs []int64,
) (jobs.Job, error) {
	if f.scheduleCalcDiffFunc != nil {
		return f.scheduleCalcDiffFunc(ctx, caller, id, blockIDs)
	}
	panic("ScheduleCalcDiff not implemented")
}

func (f fakeInfraTenantService) ScheduleApply(
	ctx context.Context,
	caller user.User,
	id int64,
	blockIDs []int64,
) (jobs.Job, error) {
	return jobs.Job{ID: 8, Workflow: "apply", Status: "pending"}, nil
}
