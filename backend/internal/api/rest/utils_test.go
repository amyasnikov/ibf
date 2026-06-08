package rest

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
)

func TestHandleError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantError  string
		wantDetail bool
	}{
		{
			name:       "gin error",
			err:        gin.Error{Err: errors.New("bad input"), Type: gin.ErrorTypeBind},
			wantStatus: http.StatusBadRequest,
			wantError:  "bad request",
			wantDetail: true,
		},
		{
			name:       "context canceled",
			err:        context.Canceled,
			wantStatus: http.StatusRequestTimeout,
			wantError:  "request canceled",
		},
		{
			name:       "context deadline exceeded",
			err:        context.DeadlineExceeded,
			wantStatus: http.StatusRequestTimeout,
			wantError:  "request timed out",
		},
		{
			name:       "not found",
			err:        repository.ErrNotFound,
			wantStatus: http.StatusNotFound,
			wantError:  "not found",
		},
		{
			name:       "validation error",
			err:        meta.NewEntityValErrorField("DataSource", "name", "required"),
			wantStatus: http.StatusBadRequest,
			wantError:  "validation failed",
			wantDetail: true,
		},
		{
			name:       "duplicate field",
			err:        meta.NewDuplicateFieldError("DataSource", map[string]string{"name": "main"}),
			wantStatus: http.StatusBadRequest,
			wantError:  "validation failed",
			wantDetail: true,
		},
		{
			name:       "conflict error",
			err:        meta.NewConflictError("data source is used"),
			wantStatus: http.StatusConflict,
			wantError:  "conflict",
			wantDetail: true,
		},
		{
			name:       "unknown error",
			err:        errors.New("boom"),
			wantStatus: http.StatusInternalServerError,
			wantError:  "boom",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, body := recordErrorResponse(t, tt.err)
			if status != tt.wantStatus {
				t.Fatalf("expected status %d, got %d", tt.wantStatus, status)
			}
			if body["error"] != tt.wantError {
				t.Fatalf("expected error %q, got %v", tt.wantError, body["error"])
			}
			if tt.wantDetail {
				if _, ok := body["details"]; !ok {
					t.Fatalf("expected details in response")
				}
			}
		})
	}
}

func TestExtractPathID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("valid id", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Params = gin.Params{{Key: "id", Value: "42"}}

		id := extractPathID(c, "id")
		if id != 42 {
			t.Fatalf("expected id 42, got %d", id)
		}
		if w.Body.Len() != 0 {
			t.Fatalf("expected empty response body for valid id")
		}
	})

	t.Run("invalid id", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Params = gin.Params{{Key: "id", Value: "abc"}}

		id := extractPathID(c, "id")
		if id != 0 {
			t.Fatalf("expected id 0, got %d", id)
		}
		if w.Code != http.StatusBadRequest {
			t.Fatalf("expected status %d, got %d", http.StatusBadRequest, w.Code)
		}
		var body map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatalf("failed to parse response json: %v", err)
		}
		if body["error"] != "invalid id" {
			t.Fatalf("expected error %q, got %v", "invalid id", body["error"])
		}
	})
}

func recordErrorResponse(t *testing.T, err error) (int, map[string]any) {
	t.Helper()

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	handleError(c, err)

	body := map[string]any{}
	if w.Body.Len() > 0 {
		if parseErr := json.Unmarshal(w.Body.Bytes(), &body); parseErr != nil {
			t.Fatalf("failed to parse response json: %v", parseErr)
		}
	}
	return w.Code, body
}
