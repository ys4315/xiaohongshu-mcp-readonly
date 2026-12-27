//go:build integration

package browser

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Needs XHS_BROWSER_BIN. Opens only about:blank.
func TestChromeSaysThatItIsAutomated(t *testing.T) {
	t.Setenv("COOKIES_PATH", t.TempDir()+"/none.json")
	b := NewBrowser(true, WithBrowserBinary(os.Getenv("XHS_BROWSER_BIN")))
	defer b.Close()

	page := b.NewPage()
	assert.True(t, page.MustEval(`() => navigator.webdriver`).Bool())
	for _, flag := range b.launcher.FormatArgs() {
		assert.NotContains(t, flag, "no-sandbox")
		assert.NotContains(t, flag, "fingerprint")
	}
}
