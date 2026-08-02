package rest

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"github.com/amyasnikov/iacinator/internal/domain/user"
)

type fakeJobService struct {
	jobService
	cancelFunc func(ctx context.Context, caller user.User, id int64) error
}

func (f fakeJobService) Cancel(ctx context.Context, caller user.User, id int64) error {
	return f.cancelFunc(ctx, caller, id)
}

func TestJobControllerCancel(t *testing.T) {
	gin.SetMode(gin.TestMode)
	called := false
	controller := NewJobController(
		fakeJobService{cancelFunc: func(_ context.Context, caller user.User, id int64) error {
			called = true
			assert.Equal(t, int64(1), caller.ID)
			assert.Equal(t, int64(10), id)
			return nil
		}},
	)
	router := gin.New()
	router.Use(MockAuthMiddleware())
	controller.Register(router)

	request := httptest.NewRequest(http.MethodPost, "/jobs/10/cancel", http.NoBody)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	assert.True(t, called)
	assert.Equal(t, http.StatusOK, response.Code)
	var body MessageResponse
	assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &body))
	assert.Equal(t, "job 10 cancelled", body.Message)
}
