package main

import (
	"testing"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRequirePublicURL(t *testing.T) {
	t.Cleanup(func() { viper.Set("public_url", nil) })
	for raw, want := range map[string]string{
		"https://infrabuf.example.com":     "https://infrabuf.example.com",
		"http://10.0.0.5:8009/infrabuf/":   "http://10.0.0.5:8009/infrabuf",
		"https://infrabuf.example.com/ui/": "https://infrabuf.example.com/ui",
	} {
		viper.Set("public_url", raw)
		got, err := requirePublicURL()
		require.NoError(t, err, raw)
		assert.Equal(t, want, got.String(), raw)
	}

	viper.Set("public_url", " https://infrabuf.example.com/ ")
	got, err := requirePublicURL()
	require.NoError(t, err)
	assert.Equal(t, "https://infrabuf.example.com", got.String())

	viper.Set("public_url", "")
	got, err = requirePublicURL()
	require.NoError(t, err)
	assert.Nil(t, got)

	for _, raw := range []string{
		"infrabuf.example.com", "ftp://infrabuf.example.com", "https://", "https://host/?a=1", "https://host/#x",
		"https://user:secret@host", "://", "https://host:port",
	} {
		viper.Set("public_url", raw)
		_, err := requirePublicURL()
		assert.Error(t, err, raw)
	}
}
