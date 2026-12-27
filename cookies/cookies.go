package cookies

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/pkg/errors"
)

// RawMessage preserves cookie fields while wrapping legacy arrays in the v2 envelope.
type sessionFile struct {
	Version int             `json:"version"`
	SavedAt string          `json:"saved_at,omitempty"`
	Cookies json.RawMessage `json:"cookies"`
}

const localCookiesPath = "cookies.json"

type Cookier interface {
	LoadCookies() ([]byte, error)
	SaveCookies(data []byte) error
}

type localCookie struct {
	path string
}

func NewLoadCookie(path string) Cookier {
	if path == "" {
		panic("path is required")
	}

	return &localCookie{
		path: path,
	}
}

// LoadCookies accepts both legacy arrays and the v2 session envelope.
func (c *localCookie) LoadCookies() ([]byte, error) {

	data, err := os.ReadFile(c.path)
	if err != nil {
		return nil, errors.Wrap(err, "failed to read cookies from tmp file")
	}

	var f sessionFile
	if err := json.Unmarshal(data, &f); err == nil && len(f.Cookies) > 0 {
		return f.Cookies, nil
	}

	return data, nil
}

// SaveCookies puts the new login in place in one step. No cookies is a fault,
// never a reason to replace the login that is there.
func (c *localCookie) SaveCookies(cks []byte) error {
	var some []json.RawMessage
	if err := json.Unmarshal(cks, &some); err != nil || len(some) == 0 {
		return errors.New("no cookies to save")
	}

	data, err := json.MarshalIndent(sessionFile{
		Version: 2,
		SavedAt: time.Now().Format(time.RFC3339),
		Cookies: json.RawMessage(cks),
	}, "", "  ")
	if err != nil {
		return errors.Wrap(err, "marshal session file failed")
	}

	if dir := filepath.Dir(c.path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0700); err != nil {
			return errors.Wrap(err, "create cookies dir failed")
		}
	}

	fresh := c.path + ".new"
	if err := os.WriteFile(fresh, data, 0600); err != nil {
		return err
	}
	if err := os.Chmod(fresh, 0600); err != nil {
		return err
	}
	return os.Rename(fresh, c.path)
}

func GetCookiesFilePath() string {
	if path := os.Getenv("COOKIES_PATH"); path != "" {
		return path
	}
	return localCookiesPath
}

func GetCookiesFilePathForSite(site string) string {
	base := GetCookiesFilePath()
	if site == "" || site == "xiaohongshu" {
		return base
	}
	return filepath.Join(filepath.Dir(base), fmt.Sprintf("cookies-%s.json", site))
}
