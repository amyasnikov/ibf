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
	context := &ValidationContext{
		UserContext: map[string]any{"environment": "prod"},
	}
	values := map[string]any{
		"region":   "us-east-1",
		"replicas": float64(3),
	}

	err := GojaBackend{}.ValidateValues(code, context, values)

	assert.NoError(t, err)
}

func TestGojaBackendValidateValuesMutatesUserContext(t *testing.T) {
	t.Parallel()

	code := `
		function validate(values, context) {
			context.userContext.environment = "stage";
			context.userContext.flags.legacy = false;
			context.userContext.region = values.region;
			delete context.userContext.removeMe;
		}
	`
	context := &ValidationContext{
		UserContext: map[string]any{
			"environment": "prod",
			"flags":       map[string]any{"legacy": true},
			"removeMe":    "gone",
		},
	}

	err := GojaBackend{}.ValidateValues(code, context, map[string]any{"region": "eu-west-1"})

	assert.NoError(t, err)
	assert.Equal(t, map[string]any{
		"environment": "stage",
		"flags":       map[string]any{"legacy": false},
		"region":      "eu-west-1",
	}, context.UserContext)
}

func TestGojaBackendValidateValuesCanReplaceUserContext(t *testing.T) {
	t.Parallel()

	code := `
		function validate(values, context) {
			context.userContext = {created: true};
		}
	`
	context := &ValidationContext{}

	err := GojaBackend{}.ValidateValues(code, context, map[string]any{})

	assert.NoError(t, err)
	assert.Equal(t, map[string]any{"created": true}, context.UserContext)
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

			err := GojaBackend{}.ValidateValues(tt.code, &ValidationContext{}, map[string]any{})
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
		context     *ValidationContext
		values      map[string]any
		wantErrText string
	}{
		{
			name:        "invalid javascript",
			code:        "function validate(",
			context:     &ValidationContext{},
			values:      map[string]any{},
			wantErrText: "invalid javascript",
		},
		{
			name:        "missing validate function",
			code:        "const helper = function() { return true; };",
			context:     &ValidationContext{},
			values:      map[string]any{},
			wantErrText: "validator must define validate(values, context) function",
		},
		{
			name:        "invalid validation context",
			code:        "function validate() { return true; }",
			context:     &ValidationContext{UserContext: map[string]any{"bad": func() {}}},
			values:      map[string]any{},
			wantErrText: "invalid validation context",
		},
		{
			name:        "invalid values",
			code:        "function validate() { return true; }",
			context:     &ValidationContext{},
			values:      map[string]any{"bad": func() {}},
			wantErrText: "invalid values",
		},
		{
			name:        "thrown javascript error",
			code:        `function validate() { throw new Error("boom"); }`,
			context:     &ValidationContext{},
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

func TestGojaBackendValidateValuesTreatsEmptyValuesAsNull(t *testing.T) {
	t.Parallel()

	code := `
		function validate(values, context) {
			if (values !== null) {
				return "expected null values";
			}
		}
	`

	err := GojaBackend{}.ValidateValues(code, &ValidationContext{}, nil)

	assert.NoError(t, err)
}

func TestGojaBackendValidateValuesTimesOut(t *testing.T) {
	err := GojaBackend{Timeout: 20 * time.Millisecond}.ValidateValues(
		"function validate() { while (true) {} }",
		&ValidationContext{},
		map[string]any{},
	)

	assert.ErrorContains(t, err, "validator execution timed out")
}
