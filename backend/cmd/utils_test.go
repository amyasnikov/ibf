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
		"https://ibf.example.com":     "https://ibf.example.com",
		"http://10.0.0.5:8009/ibf/":   "http://10.0.0.5:8009/ibf",
		"https://ibf.example.com/ui/": "https://ibf.example.com/ui",
	} {
		viper.Set("public_url", raw)
		got, err := requirePublicURL()
		require.NoError(t, err, raw)
		assert.Equal(t, want, got.String(), raw)
	}

	viper.Set("public_url", " https://ibf.example.com/ ")
	got, err := requirePublicURL()
	require.NoError(t, err)
	assert.Equal(t, "https://ibf.example.com", got.String())

	viper.Set("public_url", "")
	got, err = requirePublicURL()
	require.NoError(t, err)
	assert.Nil(t, got)

	for _, raw := range []string{
		"ibf.example.com", "ftp://ibf.example.com", "https://", "https://host/?a=1", "https://host/#x",
		"https://user:secret@host", "://", "https://host:port",
	} {
		viper.Set("public_url", raw)
		_, err := requirePublicURL()
		assert.Error(t, err, raw)
	}
}
