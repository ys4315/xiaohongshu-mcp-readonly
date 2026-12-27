//go:build integration

package xiaohongshu

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/sinmentis/xiaohongshu-mcp-readonly/browser"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// An invented site on this machine, read with a real Chrome (XHS_BROWSER_BIN).
func TestInventedSite(t *testing.T) {
	t.Setenv("COOKIES_PATH", t.TempDir()+"/none.json")
	var visits atomic.Int32
	blocked := atomic.Bool{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if r.URL.Path == "/website-login/captcha" {
			fmt.Fprint(w, "<p>verify</p>")
			return
		}
		if r.URL.Path == "/favicon.ico" {
			return
		}
		visits.Add(1)
		if blocked.Load() {
			http.Redirect(w, r, "/website-login/captcha", http.StatusFound)
			return
		}
		fmt.Fprint(w, `<p>x</p><script>window.__INITIAL_STATE__ = {
			search: {state: "success", feeds: {_value: [
				{id: "a1", xsecToken: "T", modelType: "note", noteCard: {displayTitle: "invented"}}, {id: "b", modelType: "live"}]}},
			note: {noteDetailMap: {a1: {note: {noteId: "a1", title: "invented", desc: "text"}, comments: {list: []}}}}}</script>`)
	}))
	defer server.Close()
	before := currentSite
	currentSite = SiteConfig{Name: before.Name, Base: server.URL, Home: server.URL, Login: server.URL}
	defer func() { currentSite = before }()

	b := browser.NewBrowser(true)
	defer b.Close()

	feeds, err := NewSearchAction(b.NewPage()).Search(context.Background(), "word")
	require.NoError(t, err)
	require.Len(t, feeds, 1)
	assert.Equal(t, "a1", feeds[0].ID)

	note, err := NewFeedDetailAction(b.NewPage()).GetFeedDetailWithConfig(context.Background(), "a1", "T", false, CommentLoadConfig{})
	require.NoError(t, err)
	assert.Equal(t, "text", note.Note.Desc)
	assert.Equal(t, int32(2), visits.Load())

	// A captcha stops both, after one visit each.
	blocked.Store(true)
	_, err = NewSearchAction(b.NewPage()).Search(context.Background(), "word")
	assert.ErrorIs(t, err, ErrSearchVerificationRequired)
	_, err = NewFeedDetailAction(b.NewPage()).GetFeedDetailWithConfig(context.Background(), "a1", "T", false, CommentLoadConfig{})
	assert.ErrorIs(t, err, ErrSearchVerificationRequired)
	assert.Equal(t, int32(4), visits.Load())
}
