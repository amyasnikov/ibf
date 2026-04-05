//go:build integration

package iac

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amyasnikov/iacinator/internal/domain/provider"
	"github.com/amyasnikov/iacinator/internal/infra/iac"
)

func TestFillProviderSchema_TLS(t *testing.T) {
	tfPath, err := exec.LookPath("terraform")
	if err != nil {
		t.Skip("terraform binary not found in PATH")
	}

	cacheDir, err := os.MkdirTemp("", "iacinator-tf-cache-*")
	require.NoError(t, err)
	defer os.RemoveAll(cacheDir)
	t.Setenv("TF_PLUGIN_CACHE_DIR", cacheDir)

	adapter, err := iac.NewTerraformAdapter(tfPath)
	require.NoError(t, err)

	pt := &provider.ProviderType{
		Name:    "tls",
		Link:    "hashicorp/tls",
		Version: "4.0.6",
	}

	ctx := context.Background()
	require.NoError(t, adapter.FillProviderSchema(ctx, pt))

	require.False(t, pt.Schema.IsEmpty())

	t.Run("provider config schema has proxy block", func(t *testing.T) {
		require.NotNil(t, pt.Schema.Provider)

		var schema map[string]any
		require.NoError(t, json.Unmarshal(pt.Schema.Provider, &schema))

		assert.Equal(t, "object", schema["type"])
		assert.Equal(t, false, schema["additionalProperties"])

		props, ok := schema["properties"].(map[string]any)
		require.True(t, ok)

		proxy, ok := props["proxy"].(map[string]any)
		require.True(t, ok, "proxy nested block must be converted to a property")
		assert.Equal(t, "array", proxy["type"], "proxy is a list block")

		items, ok := proxy["items"].(map[string]any)
		require.True(t, ok)
		assert.Equal(t, "object", items["type"])

		proxyProps, ok := items["properties"].(map[string]any)
		require.True(t, ok)
		for _, attr := range []string{"url", "username", "password", "from_env"} {
			assert.Contains(t, proxyProps, attr)
		}
	})

	t.Run("tls_private_key resource schema", func(t *testing.T) {
		raw, ok := pt.Schema.Resources["tls_private_key"]
		require.True(t, ok, "tls_private_key resource must be present")

		var schema map[string]any
		require.NoError(t, json.Unmarshal(raw, &schema))

		assert.Equal(t, "object", schema["type"])
		assert.Equal(t, false, schema["additionalProperties"])

		props, ok := schema["properties"].(map[string]any)
		require.True(t, ok)

		algo, ok := props["algorithm"].(map[string]any)
		require.True(t, ok, "algorithm property must exist")
		assert.Equal(t, "string", algo["type"])

		_, hasRSABits := props["rsa_bits"]
		assert.True(t, hasRSABits, "rsa_bits property must exist")

		_, hasPrivateKeyPEM := props["private_key_pem"]
		assert.True(t, hasPrivateKeyPEM, "computed attribute private_key_pem must be present")

		required, ok := schema["required"].([]any)
		require.True(t, ok)
		assert.Contains(t, required, "algorithm")
		assert.NotContains(t, required, "rsa_bits", "optional attribute must not be required")
		assert.NotContains(t, required, "private_key_pem", "computed-only attribute must not be required")
	})
}
