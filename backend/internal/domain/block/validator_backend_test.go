package block

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestGojaBackendValidate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		code        string
		wantErrText string
	}{
		{
			name: "valid validate function",
			code: "function validate(values, context) { return true; }",
		},
		{
			name:        "invalid javascript",
			code:        "function validate(",
			wantErrText: "invalid javascript",
		},
		{
			name:        "missing validate function",
			code:        "const helper = function() { return true; };",
			wantErrText: "validator must define validate(values, context) function",
		},
		{
			name:        "validate is not function",
			code:        "const validate = true;",
			wantErrText: "validator must define validate(values, context) function",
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

func TestGojaBackendValidateValuesUsesContextAndValues(t *testing.T) {
	t.Parallel()

	code := `
		function validate(values, context) {
			if (context.UserContext !== undefined) {
				return "pascal case context key leaked";
			}
			if (context.userContext.environment !== "prod") {
				return "wrong context";
			}
			if (values.region !== "us-east-1" || values.replicas !== 3) {
				return false;
			}
		}
	`
	context := ValidationContext{
		UserContext: map[string]any{"environment": "prod"},
	}
	values := map[string]any{
		"region":   "us-east-1",
		"replicas": float64(3),
	}

	err := GojaBackend{}.ValidateValues(code, context, values)

	assert.NoError(t, err)
}

func TestGojaBackendValidateValuesMutatesValues(t *testing.T) {
	t.Parallel()

	code := `
		function validate(values, context) {
			values.region = context.userContext.region;
			values.replicas = values.replicas + 1;
			values.tags.owner = "platform";
			delete values.removeMe;
		}
	`
	context := ValidationContext{
		UserContext: map[string]any{"region": "eu-west-1"},
	}
	values := map[string]any{
		"replicas": float64(2),
		"tags":     map[string]any{"environment": "prod"},
		"removeMe": "gone",
	}

	err := GojaBackend{}.ValidateValues(code, context, values)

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

			err := GojaBackend{}.ValidateValues(tt.code, ValidationContext{}, map[string]any{})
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
			wantErrText: "validator must define validate(values, context) function",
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

			err := GojaBackend{}.ValidateValues(tt.code, tt.context, tt.values)
			assert.ErrorContains(t, err, tt.wantErrText)
		})
	}
}

func TestGojaBackendValidateValuesTreatsEmptyValuesAsObject(t *testing.T) {
	t.Parallel()

	code := `
		function validate(values, context) {
			if (values === null || typeof values !== "object") {
				return "expected values object";
			}
		}
	`

	err := GojaBackend{}.ValidateValues(code, ValidationContext{}, nil)

	assert.NoError(t, err)
}

func TestGojaBackendValidateValuesRejectsNilValuesMutation(t *testing.T) {
	t.Parallel()

	code := `
		function validate(values) {
			values.created = true;
		}
	`

	err := GojaBackend{}.ValidateValues(code, ValidationContext{}, nil)

	assert.ErrorContains(t, err, "cannot persist values mutations to nil map")
}

func TestGojaBackendValidateValuesTimesOut(t *testing.T) {
	err := GojaBackend{Timeout: 20 * time.Millisecond}.ValidateValues(
		"function validate() { while (true) {} }",
		ValidationContext{},
		map[string]any{},
	)

	assert.ErrorContains(t, err, "validator execution timed out")
}
