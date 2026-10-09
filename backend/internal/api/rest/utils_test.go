package rest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
)

func TestHandleError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name         string
		err          error
		wantStatus   int
		wantCategory meta.ErrorKind
		wantDetail   string
		wantExtra    bool
	}{
		{
			name:         "gin error",
			err:          gin.Error{Err: errors.New("bad input"), Type: gin.ErrorTypeBind},
			wantStatus:   http.StatusBadRequest,
			wantCategory: ErrorKindMalformed,
			wantDetail:   "bad input",
		},
		{
			name:         "invalid query number",
			err:          &strconv.NumError{Func: "ParseBool", Num: "invalid", Err: strconv.ErrSyntax},
			wantStatus:   http.StatusBadRequest,
			wantCategory: ErrorKindMalformed,
			wantDetail:   "invalid query parameter",
		},
		{
			name:         "context canceled",
			err:          context.Canceled,
			wantStatus:   http.StatusGatewayTimeout,
			wantCategory: ErrorKindTimeout,
			wantDetail:   "request canceled",
		},
		{
			name:         "context deadline exceeded",
			err:          context.DeadlineExceeded,
			wantStatus:   http.StatusGatewayTimeout,
			wantCategory: ErrorKindTimeout,
			wantDetail:   "request timed out",
		},
		{
			name:         "not found",
			err:          repository.ErrNotFound,
			wantStatus:   http.StatusNotFound,
			wantCategory: ErrorKindNotFound,
			wantDetail:   "not found",
		},
		{
			name:         "validation error",
			err:          meta.NewEntityValErrorField("DataSource", "name", "required"),
			wantStatus:   http.StatusUnprocessableEntity,
			wantCategory: meta.ErrorKindValidation,
			wantDetail:   "DataSource validation failed. name: required.",
			wantExtra:    true,
		},
		{
			name:         "duplicate field",
			err:          meta.NewDuplicateFieldError("DataSource", map[string]string{"name": "main"}),
			wantStatus:   http.StatusUnprocessableEntity,
			wantCategory: meta.ErrorKindValidation,
			wantDetail:   "DataSource already exists",
			wantExtra:    true,
		},
		{
			name:         "deletion blocked error",
			err:          meta.NewDeletionBlockedError("data source is used"),
			wantStatus:   http.StatusConflict,
			wantCategory: meta.ErrorKindDeletionBlocked,
			wantDetail:   "data source is used",
		},
		{
			name:         "conflict error",
			err:          meta.NewConflictError("job is not pending or running"),
			wantStatus:   http.StatusConflict,
			wantCategory: meta.ErrorKindConflict,
			wantDetail:   "job is not pending or running",
		},
		{
			name: "entity locked error",
			err: meta.EntityLockedError{
				Entity:   meta.EntityTypeInfraScope,
				EntityID: 7,
				JobID:    12,
				Reason:   "apply_planned",
			},
			wantStatus:   http.StatusConflict,
			wantCategory: meta.ErrorKindEntityLocked,
			wantDetail:   "infra scope is locked",
			wantExtra:    true,
		},
		{
			name: "wrapped entity locked error",
			err: fmt.Errorf("schedule apply: %w", meta.EntityLockedError{
				Entity:   meta.EntityTypeInfraScope,
				EntityID: 7,
				JobID:    12,
				Reason:   "apply_planned",
			}),
			wantStatus:   http.StatusConflict,
			wantCategory: meta.ErrorKindEntityLocked,
			wantDetail:   "infra scope is locked",
			wantExtra:    true,
		},
		{
			name:         "unknown error",
			err:          errors.New("boom"),
			wantStatus:   http.StatusInternalServerError,
			wantCategory: ErrorKindUnexpected,
			wantDetail:   "boom",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, body := recordErrorResponse(t, tt.err)
			if status != tt.wantStatus {
				t.Fatalf("expected status %d, got %d", tt.wantStatus, status)
			}
			if body["code"] != float64(tt.wantStatus) {
				t.Fatalf("expected code %d, got %v", tt.wantStatus, body["code"])
			}
			if body["category"] != string(tt.wantCategory) {
				t.Fatalf("expected category %q, got %v", tt.wantCategory, body["category"])
			}
			if body["detail"] != tt.wantDetail {
				t.Fatalf("expected detail %q, got %v", tt.wantDetail, body["detail"])
			}
			if tt.wantExtra {
				if _, ok := body["extra"]; !ok {
					t.Fatalf("expected extra in response")
				}
			} else if _, ok := body["extra"]; ok {
				t.Fatalf("expected no extra in response")
			}
		})
	}
}

func TestBindingValidationErrorUsesRequestFieldPath(t *testing.T) {
	type nestedRequest struct {
		BindDN string `json:"bind_dn" binding:"max=3"`
	}
	type request struct {
		LDAP nestedRequest `json:"ldap"`
	}

	err := binding.Validator.ValidateStruct(request{LDAP: nestedRequest{BindDN: "too long"}})
	apiErr := NewApiError(err)

	if apiErr.Category != meta.ErrorKindValidation {
		t.Fatalf("expected validation category, got %q", apiErr.Category)
	}
	extra, ok := apiErr.Extra.(meta.EntityValidationError)
	if !ok || len(extra.FieldErrors) != 1 {
		t.Fatalf("expected one field error, got %#v", apiErr.Extra)
	}
	fieldErr := extra.FieldErrors[0]
	if fieldErr.FieldName != "ldap.bind_dn" || fieldErr.ErrorMessage != "must be at most 3" {
		t.Fatalf("unexpected field error: %#v", fieldErr)
	}
}

func TestDuplicateErrorUsesFieldErrors(t *testing.T) {
	apiErr := NewApiError(meta.NewDuplicateFieldError("Team", map[string]string{
		"ShortName": "platform",
	}))

	extra, ok := apiErr.Extra.(meta.EntityValidationError)
	if !ok || len(extra.FieldErrors) != 1 {
		t.Fatalf("expected one field error, got %#v", apiErr.Extra)
	}
	fieldErr := extra.FieldErrors[0]
	if fieldErr.FieldName != "short_name" || fieldErr.ErrorMessage != "already exists" {
		t.Fatalf("unexpected field error: %#v", fieldErr)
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
		if body["category"] != string(ErrorKindMalformed) {
			t.Fatalf("expected category %q, got %v", ErrorKindMalformed, body["category"])
		}
		if body["detail"] != "invalid id" {
			t.Fatalf("expected detail %q, got %v", "invalid id", body["detail"])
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
