package cookies

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetCookiesFilePath(t *testing.T) {
	t.Run("explicit path wins", func(t *testing.T) {
		t.Setenv("COOKIES_PATH", "/custom/cookies.json")

		assert.Equal(t, "/custom/cookies.json", GetCookiesFilePath())
	})

	t.Run("default never adopts a shared temp file", func(t *testing.T) {
		tmp := t.TempDir()
		t.Setenv("TMPDIR", tmp)
		t.Setenv("COOKIES_PATH", "")
		assert.NoError(t, os.WriteFile(filepath.Join(tmp, "cookies.json"), []byte("[]"), 0644))
		t.Chdir(t.TempDir())

		assert.Equal(t, "cookies.json", GetCookiesFilePath())
	})
}

func TestLoadSaveCookies(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cookies.json")
	c := NewLoadCookie(path)

	_, err := c.LoadCookies()
	assert.Error(t, err)

	want := []byte(`[{"name":"web_session","value":"x"}]`)
	assert.NoError(t, c.SaveCookies(want))
	got, err := c.LoadCookies()
	assert.NoError(t, err)
	assert.Equal(t, decodeJSON(t, want), decodeJSON(t, got))

	onDisk, err := os.ReadFile(path)
	assert.NoError(t, err)
	var f map[string]any
	assert.NoError(t, json.Unmarshal(onDisk, &f))
	assert.Equal(t, float64(2), f["version"])

	info, err := os.Stat(path)
	require.NoError(t, err)
	assert.True(t, info.Mode().IsRegular())
	if runtime.GOOS != "windows" {
		assert.Equal(t, os.FileMode(0600), info.Mode().Perm())
	} else {
		assert.NotZero(t, info.Mode().Perm()&0200)
	}
}

func TestSaveNothingKeepsTheLogin(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cookies.json")
	c := NewLoadCookie(path)
	want := []byte(`[{"name":"web_session","value":"x"}]`)
	require.NoError(t, c.SaveCookies(want))

	for _, nothing := range []string{"", "[]", "null", "{"} {
		assert.Error(t, c.SaveCookies([]byte(nothing)))
	}
	got, err := c.LoadCookies()
	require.NoError(t, err)
	assert.Equal(t, decodeJSON(t, want), decodeJSON(t, got))
}

func TestSaveIntoOldFileMakesItPrivate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cookies.json")
	require.NoError(t, os.WriteFile(path, []byte("[]"), 0644))
	require.NoError(t, NewLoadCookie(path).SaveCookies([]byte(`[{"name":"a"}]`)))
	info, err := os.Stat(path)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0600), info.Mode().Perm())
}

func decodeJSON(t *testing.T, data []byte) any {
	t.Helper()

	var v any
	assert.NoError(t, json.Unmarshal(data, &v))
	return v
}

func TestSaveCookies_CreatesParentDir(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "deeper", "cookies.json")

	c := NewLoadCookie(path)
	assert.NoError(t, c.SaveCookies([]byte(`[{"name":"a","value":"b"}]`)))

	got, err := c.LoadCookies()
	assert.NoError(t, err)

	var cks []map[string]string
	assert.NoError(t, json.Unmarshal(got, &cks))
	assert.Equal(t, "a", cks[0]["name"])
}

func TestGetCookiesFilePathForSite(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cookies.json")
	t.Setenv("COOKIES_PATH", path)

	assert.Equal(t, path, GetCookiesFilePathForSite("xiaohongshu"))
	assert.Equal(t, path, GetCookiesFilePathForSite(""))
	assert.Equal(t, filepath.Join(dir, "cookies-rednote.json"), GetCookiesFilePathForSite("rednote"))
}
