package browser

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResolveBrowserUsesExplicitPath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "chrome")
	require.NoError(t, os.WriteFile(path, []byte("#!/bin/sh\n"), 0755))
	t.Setenv("XHS_BROWSER_BIN", path)

	got, err := ResolveBrowser()
	require.NoError(t, err)
	assert.Equal(t, path, got)
}

func TestResolveBrowserNeverLooksForAnother(t *testing.T) {
	t.Setenv("XHS_BROWSER_BIN", filepath.Join(t.TempDir(), "missing"))
	_, err := ResolveBrowser()
	assert.ErrorContains(t, err, "invalid browser")

	if runtime.GOOS == "darwin" {
		return
	}
	t.Setenv("XHS_BROWSER_BIN", "")
	_, err = ResolveBrowser()
	assert.ErrorContains(t, err, "official Chrome")
}
