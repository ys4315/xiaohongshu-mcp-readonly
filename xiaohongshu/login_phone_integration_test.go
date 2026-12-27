//go:build integration

package xiaohongshu

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/sinmentis/xiaohongshu-mcp-readonly/browser"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// An invented login page, with a real Chrome (XHS_BROWSER_BIN).
func TestLoginInWindow(t *testing.T) {
	t.Setenv("COOKIES_PATH", t.TempDir()+"/none.json")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<script>window.__INITIAL_STATE__ = {user: {userInfo: {guest: true}}}; sent = 0; agreed = 0</script>
<div class="login-container"><div class="input-container"><form onsubmit="return false">
<label class="phone"><input placeholder="输入手机号"></label>
<label class="auth-code"><input placeholder="获取验证码"><span class="code-button" onclick="if (agreed == 1 && phone() == '13800000000') sent++">获取验证码</span></label>
<button onclick="if (sent == 1 && document.querySelector('.auth-code input').value == '123456') __INITIAL_STATE__.user.userInfo = {nickname: 'x', userId: '1'}">登录</button>
</form></div><div class="agreements"><svg width="16" height="16" onclick="agreed++"><rect width="16" height="16"/></svg></div></div>
<script>phone = () => document.querySelector('.phone input').value</script>`)
	}))
	defer server.Close()
	before := currentSite
	currentSite = SiteConfig{Name: before.Name, Base: server.URL, Home: server.URL, Login: server.URL}
	defer func() { currentSite = before }()

	b := browser.NewBrowser(true)
	defer b.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()

	in, give := io.Pipe()
	var lock sync.Mutex
	var said []string
	say := func(line string) {
		lock.Lock()
		said = append(said, line)
		lock.Unlock()
		switch {
		case strings.HasPrefix(line, "OPEN"):
			go fmt.Fprint(give, "hello\n13800000000\n")
		case strings.HasPrefix(line, "CLICKED: send"):
			go fmt.Fprint(give, "000000\n123456\n") // a wrong code, then the right one
		}
	}
	require.NoError(t, NewLogin(b.NewPage()).LoginInWindow(ctx, in, say))
	lock.Lock()
	defer lock.Unlock()
	all := strings.Join(said, "\n")
	assert.NotContains(t, all, "NOT FOUND")
	assert.NotContains(t, all, "13800000000")
	assert.NotContains(t, all, "123456")
}
