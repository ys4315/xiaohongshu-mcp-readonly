package configs

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestProxyFromEnv(t *testing.T) {
	t.Run("未设为空", func(t *testing.T) {
		t.Setenv("XHS_PROXY", "")
		assert.Equal(t, "", ProxyFromEnv())
	})
	t.Run("读取代理地址", func(t *testing.T) {
		t.Setenv("XHS_PROXY", "socks5://127.0.0.1:1080")
		assert.Equal(t, "socks5://127.0.0.1:1080", ProxyFromEnv())
	})
}

func TestBrowserConfig(t *testing.T) {
	SetBrowser("/usr/bin/chromium")

	assert.Equal(t, "/usr/bin/chromium", BrowserBin())
}
