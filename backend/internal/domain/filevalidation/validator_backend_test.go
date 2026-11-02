package filevalidation

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/ports/api"
)

func newBackendTestBlock(values map[string]any) *BlockRepr {
	return &BlockRepr{
		ID:       5,
		Name:     "network-prod",
		Template: meta.Link{ID: 10, Name: "network"},
		Scope:    meta.Link{ID: 20, Name: "scope"},
		Infra:    meta.Link{ID: 30, Name: "infra"},
		Values:   values,
	}
}

type fakeValidationAPIClient struct {
	ctx         context.Context
	path        string
	queryParams map[string]any
	answer      api.APIAnswer
}

func (f *fakeValidationAPIClient) Get(
	ctx context.Context,
	path string,
	queryParams map[string]any,
) api.APIAnswer {
	f.ctx = ctx
	f.path = path
	f.queryParams = queryParams
	return f.answer
}

func TestGojaBackendValidate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		code        string
		wantErrText string
	}{
		{
			name: "valid validate function",
			code: "function validate(block, context) { return true; }",
		},
		{
			name:        "invalid javascript",
			code:        "function validate(",
			wantErrText: "invalid javascript",
		},
		{
			name:        "missing validate function",
			code:        "const helper = function() { return true; };",
			wantErrText: "validator must define validate(block, context) function",
		},
		{
			name:        "validate is not function",
			code:        "const validate = true;",
			wantErrText: "validator must define validate(block, context) function",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := GojaBackend{}.Validate(tt.code)
			if tt.wantErrText == "" {
				assert.NoError(t, err)
				return
			}
			assert.ErrorContains(t, err, tt.wantErrText)
		})
	}
}

func TestGojaBackendValidateTimesOut(t *testing.T) {
	err := GojaBackend{Timeout: 20 * time.Millisecond}.Validate(`
		while (true) {}
	`)

	assert.ErrorContains(t, err, "validator execution timed out")
}

func TestGojaBackendValidateValuesUsesContextAndBlock(t *testing.T) {
	t.Parallel()

	code := `
		function validate(block, context) {
			if (context.UserContext !== undefined) {
				return "pascal case context key leaked";
			}
			if (block.Values !== undefined) {
				return "pascal case block key leaked";
			}
			if (context.userContext.environment !== "prod") {
				return "wrong context";
			}
			if (block.name !== "network-prod") {
				return "wrong block";
			}
			if (block.id !== 5 || block.template.id !== 10 || block.scope.id !== 20 || block.infra.id !== 30) {
				return "wrong ids";
			}
			if (block.values.region !== "us-east-1" || block.values.replicas !== 3) {
				return false;
			}
		}
	`
	validationContext := ValidationContext{
		UserContext: map[string]any{"environment": "prod"},
	}
	values := map[string]any{
		"region":   "us-east-1",
		"replicas": float64(3),
	}

	err := GojaBackend{}.ValidateValues(context.Background(), code, validationContext, newBackendTestBlock(values))

	assert.NoError(t, err)
}

func TestGojaBackendValidateValuesMutatesValues(t *testing.T) {
	t.Parallel()

	code := `
		function validate(block, context) {
			block.values.region = context.userContext.region;
			block.values.replicas = block.values.replicas + 1;
			block.values.tags.owner = "platform";
			delete block.values.removeMe;
		}
	`
	validationContext := ValidationContext{
		UserContext: map[string]any{"region": "eu-west-1"},
	}
	values := map[string]any{
		"replicas": float64(2),
		"tags":     map[string]any{"environment": "prod"},
		"removeMe": "gone",
	}

	err := GojaBackend{}.ValidateValues(context.Background(), code, validationContext, newBackendTestBlock(values))

	assert.NoError(t, err)
	assert.Equal(t, map[string]any{
		"region":   "eu-west-1",
		"replicas": int64(3),
		"tags": map[string]any{
			"environment": "prod",
			"owner":       "platform",
		},
	}, values)
}

func TestGojaBackendValidateValuesExposesClientWithoutContextArgument(t *testing.T) {
	t.Parallel()

	type contextKey string
	ctx := context.WithValue(context.Background(), contextKey("request"), "validation")
	client := &fakeValidationAPIClient{
		answer: api.APIAnswer{
			Ok:     true,
			Status: http.StatusOK,
			Data:   map[string]any{"name": "qwerty"},
		},
	}
	code := `
		function validate(block, context) {
			if (typeof client !== "undefined") {
				return "global client leaked";
			}
			if (context.client === undefined) {
				return "context client is missing";
			}
			const response = context.client.get("/api/infras/" + block.infra.id + "/blocks", {
				scope: block.scope.id,
				name: "qwerty",
				page: 1
			});
			if (!response.ok || response.status !== 200) {
				return "bad status";
			}
			if (response.data.name !== "qwerty") {
				return "bad data";
			}
		}
	`

	err := GojaBackend{}.ValidateValues(
		ctx,
		code,
		ValidationContext{client: client},
		newBackendTestBlock(map[string]any{}),
	)

	assert.NoError(t, err)
	assert.Equal(t, ctx, client.ctx)
	assert.Equal(t, "/api/infras/30/blocks", client.path)
	assert.EqualValues(t, 20, client.queryParams["scope"])
	assert.Equal(t, "qwerty", client.queryParams["name"])
	assert.EqualValues(t, 1, client.queryParams["page"])
}

func TestGojaBackendValidateValuesClientGetValidationErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name              string
		code              string
		validationContext ValidationContext
		wantErrText       string
	}{
		{
			name: "missing API client",
			code: `
				function validate(block, context) {
					context.client.get("/api/infras", {});
				}
			`,
			wantErrText: "validation API client is not configured",
		},
		{
			name: "missing path",
			code: `
				function validate(block, context) {
					context.client.get();
				}
			`,
			validationContext: ValidationContext{client: &fakeValidationAPIClient{}},
			wantErrText:       "context.client.get path is required",
		},
		{
			name: "non-string path",
			code: `
				function validate(block, context) {
					context.client.get(12, {});
				}
			`,
			validationContext: ValidationContext{client: &fakeValidationAPIClient{}},
			wantErrText:       "context.client.get path must be a non-empty string",
		},
		{
			name: "empty path",
			code: `
				function validate(block, context) {
					context.client.get("", {});
				}
			`,
			validationContext: ValidationContext{client: &fakeValidationAPIClient{}},
			wantErrText:       "context.client.get path must be a non-empty string",
		},
		{
			name: "non-object query",
			code: `
				function validate(block, context) {
					context.client.get("/api/infras", 12);
				}
			`,
			validationContext: ValidationContext{client: &fakeValidationAPIClient{}},
			wantErrText:       "context.client.get query must be an object",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := GojaBackend{}.ValidateValues(
				context.Background(),
				tt.code,
				tt.validationContext,
				newBackendTestBlock(map[string]any{}),
			)

			assert.ErrorContains(t, err, "validation failed")
			assert.ErrorContains(t, err, tt.wantErrText)
			assert.NotContains(t, err.Error(), "GoError")
		})
	}
}

func TestGojaBackendValidateValuesResultMapping(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		code        string
		wantErrText string
	}{
		{
			name: "undefined passes",
			code: "function validate() {}",
		},
		{
			name: "null passes",
			code: "function validate() { return null; }",
		},
		{
			name: "false passes",
			code: "function validate() { return false; }",
		},
		{
			name: "empty string passes",
			code: `function validate() { return ""; }`,
		},
		{
			name: "zero passes",
			code: "function validate() { return 0; }",
		},
		{
			name:        "true fails",
			code:        "function validate() { return true; }",
			wantErrText: "true",
		},
		{
			name:        "string fails with message",
			code:        `function validate() { return "region is required"; }`,
			wantErrText: "region is required",
		},
		{
			name:        "number fails with stringified message",
			code:        "function validate() { return 12; }",
			wantErrText: "12",
		},
		{
			name:        "object fails with stringified message",
			code:        "function validate() { return {valid: false}; }",
			wantErrText: "[object Object]",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := GojaBackend{}.ValidateValues(
				context.Background(),
				tt.code,
				ValidationContext{},
				newBackendTestBlock(map[string]any{}),
			)
			if tt.wantErrText == "" {
				assert.NoError(t, err)
				return
			}
			assert.ErrorContains(t, err, tt.wantErrText)
		})
	}
}

func TestGojaBackendValidateValuesErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		code        string
		context     ValidationContext
		values      map[string]any
		wantErrText string
	}{
		{
			name:        "invalid javascript",
			code:        "function validate(",
			context:     ValidationContext{},
			values:      map[string]any{},
			wantErrText: "invalid javascript",
		},
		{
			name:        "missing validate function",
			code:        "const helper = function() { return true; };",
			context:     ValidationContext{},
			values:      map[string]any{},
			wantErrText: "validator must define validate(block, context) function",
		},
		{
			name:        "thrown javascript error",
			code:        `function validate() { throw new Error("boom"); }`,
			context:     ValidationContext{},
			values:      map[string]any{},
			wantErrText: "validation failed: Error: boom",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := GojaBackend{}.ValidateValues(
				context.Background(),
				tt.code,
				tt.context,
				newBackendTestBlock(tt.values),
			)
			assert.ErrorContains(t, err, tt.wantErrText)
		})
	}
}

func TestGojaBackendValidateValuesTreatsEmptyBlockValuesAsObject(t *testing.T) {
	t.Parallel()

	code := `
		function validate(block, context) {
			if (block.values === null || typeof block.values !== "object") {
				return "expected values object";
			}
		}
	`

	err := GojaBackend{}.ValidateValues(
		context.Background(),
		code,
		ValidationContext{},
		newBackendTestBlock(map[string]any{}),
	)

	assert.NoError(t, err)
}

func TestGojaBackendValidateValuesRejectsNilBlockValues(t *testing.T) {
	t.Parallel()

	code := `
		function validate() {
		}
	`

	err := GojaBackend{}.ValidateValues(context.Background(), code, ValidationContext{}, newBackendTestBlock(nil))

	assert.ErrorContains(t, err, "cannot persist block or block.values mutation to nil")
}

func TestGojaBackendValidateValuesTimesOut(t *testing.T) {
	err := GojaBackend{Timeout: 20 * time.Millisecond}.ValidateValues(
		context.Background(),
		"function validate() { while (true) {} }",
		ValidationContext{},
		newBackendTestBlock(map[string]any{}),
	)

	assert.ErrorContains(t, err, "validator execution timed out")
}
