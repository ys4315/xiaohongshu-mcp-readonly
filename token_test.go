package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-rod/rod"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testToken = "token-for-tests-only-0123456789"

// testRoutes is the server as a caller with the right token sees it.
func testRoutes(app *AppServer) http.Handler {
	app.token = testToken
	router := setupRoutes(app)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Header.Set("Authorization", "Bearer "+testToken)
		router.ServeHTTP(w, r)
	})
}

func TestReadingNeedsTheToken(t *testing.T) {
	app := NewAppServer(NewXiaohongshuService())
	app.token = testToken
	router := setupRoutes(app)
	ask := func(method, path, header string) int {
		r := httptest.NewRequest(method, "http://127.0.0.1:18060"+path, strings.NewReader("{}"))
		r.Header.Set("Content-Type", "application/json")
		if header != "" {
			r.Header.Set("Authorization", header)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		return w.Code
	}

	for _, path := range []string{"/mcp", "/mcp/x", "/api/v1/login/status", "/api/v1/feeds/list",
		"/api/v1/feeds/search", "/api/v1/feeds/detail", "/api/v1/user/profile"} {
		for _, header := range []string{"", "Bearer ", "Bearer wrong", testToken} {
			assert.Equal(t, http.StatusUnauthorized, ask("POST", path, header), "%s %q", path, header)
		}
	}
	assert.Equal(t, http.StatusBadRequest, ask("POST", "/api/v1/feeds/search", "Bearer "+testToken))
	assert.Equal(t, http.StatusOK, ask("GET", "/health", ""))
	assert.Equal(t, http.StatusOK, ask("GET", "/login", ""))
	assert.Equal(t, http.StatusOK, ask("GET", "/api/v1/login/session", ""))
}

func TestWithoutATokenNothingIsRead(t *testing.T) {
	router := setupRoutes(NewAppServer(NewXiaohongshuService()))
	r := httptest.NewRequest("POST", "http://127.0.0.1/api/v1/feeds/search", strings.NewReader("{}"))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Authorization", "Bearer ")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, r)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestBrowserClosesAfterUse(t *testing.T) {
	process := &fakeBrowserProcess{}
	runtime := newBrowserRuntime(func() browserProcess { return process })
	runtime.closeAfterUse = true
	for _, result := range []error{nil, assert.AnError} {
		require.ErrorIs(t, runtime.Run(context.Background(), func(*rod.Page) error { return result }), result)
		assert.Equal(t, "cold", runtime.Snapshot().State)
	}
	assert.Equal(t, int32(2), process.closes.Load())
}
