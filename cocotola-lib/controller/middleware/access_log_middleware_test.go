package middleware_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mocoarow/cocotola-1.26/cocotola-lib/controller/middleware"
)

const accessLogItemPath = "/api/items/42"

func newAccessLogRouter(t *testing.T, buf *bytes.Buffer, path string, status int) *gin.Engine {
	t.Helper()

	logger := slog.New(slog.NewJSONHandler(buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(middleware.NewAccessLogMiddleware(logger))
	router.Handle(http.MethodPost, path, func(c *gin.Context) {
		c.Status(status)
	})

	return router
}

func servePOST(t *testing.T, handler http.Handler, target string) {
	t.Helper()

	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, target, nil)
	handler.ServeHTTP(w, req)
}

func decodeLogEntry(t *testing.T, buf *bytes.Buffer) map[string]any {
	t.Helper()

	var entry map[string]any
	require.NoError(t, json.Unmarshal(buf.Bytes(), &entry))

	return entry
}

func Test_NewAccessLogMiddleware_shouldLogAtLevelMatchingStatus_whenRouteMatched(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		status int
		level  string
	}{
		{name: "2xx", status: http.StatusOK, level: "INFO"},
		{name: "3xx", status: http.StatusFound, level: "INFO"},
		{name: "4xx", status: http.StatusConflict, level: "WARN"},
		{name: "5xx", status: http.StatusInternalServerError, level: "ERROR"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			var buf bytes.Buffer
			router := newAccessLogRouter(t, &buf, accessLogItemPath, tt.status)

			// when
			servePOST(t, router, accessLogItemPath)

			// then
			assert.Equal(t, tt.level, decodeLogEntry(t, &buf)["level"])
		})
	}
}

func Test_NewAccessLogMiddleware_shouldLogWarn_whenNoRouteMatched(t *testing.T) {
	t.Parallel()

	// given
	var buf bytes.Buffer
	router := newAccessLogRouter(t, &buf, accessLogItemPath, http.StatusCreated)

	// when
	servePOST(t, router, "/no/such/route")

	// then
	assert.Equal(t, "WARN", decodeLogEntry(t, &buf)["level"])
}

func Test_NewAccessLogMiddleware_shouldLogMethod(t *testing.T) {
	t.Parallel()

	// given
	var buf bytes.Buffer
	router := newAccessLogRouter(t, &buf, accessLogItemPath, http.StatusCreated)

	// when
	servePOST(t, router, accessLogItemPath)

	// then
	assert.Equal(t, http.MethodPost, decodeLogEntry(t, &buf)["method"])
}

func Test_NewAccessLogMiddleware_shouldLogPath(t *testing.T) {
	t.Parallel()

	// given
	var buf bytes.Buffer
	router := newAccessLogRouter(t, &buf, accessLogItemPath, http.StatusCreated)

	// when
	servePOST(t, router, accessLogItemPath)

	// then
	assert.Equal(t, accessLogItemPath, decodeLogEntry(t, &buf)["path"])
}

func Test_NewAccessLogMiddleware_shouldLogStatus(t *testing.T) {
	t.Parallel()

	// given
	var buf bytes.Buffer
	router := newAccessLogRouter(t, &buf, accessLogItemPath, http.StatusCreated)

	// when
	servePOST(t, router, accessLogItemPath)

	// then
	assert.InDelta(t, float64(http.StatusCreated), decodeLogEntry(t, &buf)["status"], 0)
}

func Test_NewAccessLogMiddleware_shouldLogLatency(t *testing.T) {
	t.Parallel()

	// given
	var buf bytes.Buffer
	router := newAccessLogRouter(t, &buf, accessLogItemPath, http.StatusCreated)

	// when
	servePOST(t, router, accessLogItemPath)

	// then
	assert.Contains(t, decodeLogEntry(t, &buf), "latency")
}

func Test_NewAccessLogMiddleware_shouldNotLogQueryString_whenQueryGiven(t *testing.T) {
	t.Parallel()

	// given
	var buf bytes.Buffer
	router := newAccessLogRouter(t, &buf, accessLogItemPath, http.StatusCreated)

	// when
	servePOST(t, router, accessLogItemPath+"?token=query-secret-value")

	// then
	assert.NotContains(t, buf.String(), "query-secret-value")
}

func Test_NewAccessLogMiddleware_shouldNotLog_whenPathIsRoot(t *testing.T) {
	t.Parallel()

	// given
	var buf bytes.Buffer
	router := newAccessLogRouter(t, &buf, middleware.RootPath, http.StatusOK)

	// when
	servePOST(t, router, middleware.RootPath)

	// then
	assert.Empty(t, buf.String())
}
