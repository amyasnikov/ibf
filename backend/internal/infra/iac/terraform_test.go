package iac

import (
	"crypto/sha256"
	"encoding/json"
	"testing"

	tfjson "github.com/hashicorp/terraform-json"
	"github.com/stretchr/testify/require"
)

func TestTerraformPlanDigestUsesCanonicalJSON(t *testing.T) {
	t.Parallel()

	var plan tfjson.Plan
	require.NoError(t, json.Unmarshal([]byte(`{"format_version":"1.2","terraform_version":"1.8.0"}`), &plan))

	digest, err := terraformPlanDigest(&plan)
	require.NoError(t, err)
	canonical, err := json.Marshal(&plan)
	require.NoError(t, err)
	want := sha256.Sum256(canonical)
	require.Equal(t, want[:], digest)
}
