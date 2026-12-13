package controller_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mocoarow/cocotola-1.26/cocotola-lib/controller"
)

const (
	corsTestPath        = "/cors-test"
	corsTestUnknownPath = "/cors-test-unknown"
	corsTestHost        = "api.cocotola.test:8443"
	corsTestBody        = "handled"
	corsAllowedOrigin   = "https://app.cocotola.test"
	corsAllowedOrigin2  = "http://localhost:5173"
	corsDeniedOrigin    = "https://evil.test"
)

// The handler answers 202 so a pass-through is told apart from a CORS response.
const corsTestHandlerStatus = http.StatusAccepted

func credentialsCORSConfig() *controller.CORSConfig {
	return &controller.CORSConfig{
		AllowOrigins:     corsAllowedOrigin + ", " + corsAllowedOrigin2,
		AllowMethods:     "get, PUT,get",
		AllowHeaders:     "authorization, x-token-delivery,Authorization",
		AllowCredentials: true,
	}
}

func noCredentialsCORSConfig() *controller.CORSConfig {
	return &controller.CORSConfig{
		AllowOrigins:     corsAllowedOrigin,
		AllowMethods:     "POST",
		AllowHeaders:     "",
		AllowCredentials: false,
	}
}

func wildcardCORSConfig() *controller.CORSConfig {
	return &controller.CORSConfig{
		AllowOrigins:     "*",
		AllowMethods:     "GET,patch",
		AllowHeaders:     "x-request-id",
		AllowCredentials: false,
	}
}

func newCORSRouter(t *testing.T, cfg *controller.CORSConfig) http.Handler {
	t.Helper()

	corsMiddleware, err := controller.NewCORSMiddleware(cfg)
	require.NoError(t, err)

	router := gin.New()
	router.Use(corsMiddleware)
	handle := func(c *gin.Context) {
		c.String(corsTestHandlerStatus, corsTestBody)
	}
	router.GET(corsTestPath, handle)
	router.OPTIONS(corsTestPath, handle)

	return router
}

func serveCORS(t *testing.T, h http.Handler, method, path string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequestWithContext(context.Background(), method, path, nil)
	req.Host = corsTestHost
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)

	return w
}

// corsHeaders keeps only the response headers a CORS middleware writes.
func corsHeaders(w *httptest.ResponseRecorder) http.Header {
	res := http.Header{}
	for k, v := range w.Header() {
		if k == "Vary" || strings.HasPrefix(k, "Access-Control-") {
			res[k] = v
		}
	}

	return res
}

func preflightHeaders(origin string) map[string]string {
	return map[string]string{
		"Origin":                         origin,
		"Access-Control-Request-Method":  http.MethodPut,
		"Access-Control-Request-Headers": "authorization",
	}
}

func Test_NewCORSMiddleware_shouldCallHandler_whenOriginMissing(t *testing.T) {
	t.Parallel()

	// given
	router := newCORSRouter(t, credentialsCORSConfig())

	// when
	w := serveCORS(t, router, http.MethodGet, corsTestPath, nil)

	// then
	assert.Equal(t, corsTestHandlerStatus, w.Code)
}

func Test_NewCORSMiddleware_shouldNotSetCORSHeaders_whenOriginMissing(t *testing.T) {
	t.Parallel()

	// given
	router := newCORSRouter(t, credentialsCORSConfig())

	// when
	w := serveCORS(t, router, http.MethodGet, corsTestPath, nil)

	// then
	assert.Empty(t, corsHeaders(w))
}

var sameOriginTests = []struct {
	name   string
	method string
	origin string
}{
	{name: "http GET", method: http.MethodGet, origin: "http://" + corsTestHost},
	{name: "https GET", method: http.MethodGet, origin: "https://" + corsTestHost},
	{name: "https OPTIONS", method: http.MethodOptions, origin: "https://" + corsTestHost},
}

func Test_NewCORSMiddleware_shouldCallHandler_whenOriginIsSameOrigin(t *testing.T) {
	t.Parallel()

	for _, tt := range sameOriginTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			router := newCORSRouter(t, credentialsCORSConfig())

			// when
			w := serveCORS(t, router, tt.method, corsTestPath, map[string]string{"Origin": tt.origin})

			// then
			assert.Equal(t, corsTestHandlerStatus, w.Code)
		})
	}
}

func Test_NewCORSMiddleware_shouldNotSetCORSHeaders_whenOriginIsSameOrigin(t *testing.T) {
	t.Parallel()

	for _, tt := range sameOriginTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			router := newCORSRouter(t, credentialsCORSConfig())

			// when
			w := serveCORS(t, router, tt.method, corsTestPath, map[string]string{"Origin": tt.origin})

			// then
			assert.Empty(t, corsHeaders(w))
		})
	}
}

func Test_NewCORSMiddleware_shouldCallHandler_whenOriginAllowed(t *testing.T) {
	t.Parallel()

	// given
	router := newCORSRouter(t, credentialsCORSConfig())

	// when
	w := serveCORS(t, router, http.MethodGet, corsTestPath, map[string]string{"Origin": corsAllowedOrigin})

	// then
	assert.Equal(t, corsTestHandlerStatus, w.Code)
}

func Test_NewCORSMiddleware_shouldSetSimpleHeaders_whenOriginAllowedWithCredentials(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		origin string
	}{
		{name: "first origin", origin: corsAllowedOrigin},
		{name: "second origin after a space", origin: corsAllowedOrigin2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			router := newCORSRouter(t, credentialsCORSConfig())

			// when
			w := serveCORS(t, router, http.MethodGet, corsTestPath, map[string]string{"Origin": tt.origin})

			// then
			assert.Equal(t, http.Header{
				"Access-Control-Allow-Origin":      {tt.origin},
				"Access-Control-Allow-Credentials": {"true"},
				"Vary":                             {"Origin"},
			}, corsHeaders(w))
		})
	}
}

func Test_NewCORSMiddleware_shouldSetSimpleHeaders_whenOriginAllowedWithoutCredentials(t *testing.T) {
	t.Parallel()

	// given
	router := newCORSRouter(t, noCredentialsCORSConfig())

	// when
	w := serveCORS(t, router, http.MethodGet, corsTestPath, map[string]string{"Origin": corsAllowedOrigin})

	// then
	assert.Equal(t, http.Header{
		"Access-Control-Allow-Origin": {corsAllowedOrigin},
		"Vary":                        {"Origin"},
	}, corsHeaders(w))
}

func Test_NewCORSMiddleware_shouldCallHandler_whenConfiguredOriginHasUpperCaseAndRequestIsLowerCase(t *testing.T) {
	t.Parallel()

	// given
	cfg := noCredentialsCORSConfig()
	cfg.AllowOrigins = "https://App.Cocotola.test"
	router := newCORSRouter(t, cfg)

	// when
	w := serveCORS(t, router, http.MethodGet, corsTestPath, map[string]string{"Origin": "https://app.cocotola.test"})

	// then
	assert.Equal(t, corsTestHandlerStatus, w.Code)
}

func Test_NewCORSMiddleware_shouldRespond403_whenOriginDenied(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		origin string
	}{
		{name: "other host", origin: corsDeniedOrigin},
		{name: "null origin", origin: "null"},
		{name: "allowed origin as prefix", origin: corsAllowedOrigin + ".evil.test"},
		{name: "allowed host with other scheme", origin: "http://app.cocotola.test"},
		{name: "upper-case request origin", origin: "https://App.Cocotola.test"},
		{name: "same host with other port", origin: "https://api.cocotola.test"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			router := newCORSRouter(t, credentialsCORSConfig())

			// when
			w := serveCORS(t, router, http.MethodGet, corsTestPath, map[string]string{"Origin": tt.origin})

			// then
			assert.Equal(t, http.StatusForbidden, w.Code)
		})
	}
}

func Test_NewCORSMiddleware_shouldNotCallHandler_whenOriginDenied(t *testing.T) {
	t.Parallel()

	// given
	router := newCORSRouter(t, credentialsCORSConfig())

	// when
	w := serveCORS(t, router, http.MethodGet, corsTestPath, map[string]string{"Origin": corsDeniedOrigin})

	// then
	assert.Empty(t, w.Body.String())
}

func Test_NewCORSMiddleware_shouldNotSetCORSHeaders_whenOriginDenied(t *testing.T) {
	t.Parallel()

	// given
	router := newCORSRouter(t, credentialsCORSConfig())

	// when
	w := serveCORS(t, router, http.MethodGet, corsTestPath, map[string]string{"Origin": corsDeniedOrigin})

	// then
	assert.Empty(t, corsHeaders(w))
}

func Test_NewCORSMiddleware_shouldRespond204_whenPreflightFromAllowedOrigin(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		path    string
		headers map[string]string
	}{
		{name: "routed path", path: corsTestPath, headers: preflightHeaders(corsAllowedOrigin)},
		{name: "unrouted path", path: corsTestUnknownPath, headers: preflightHeaders(corsAllowedOrigin)},
		{name: "without request method header", path: corsTestPath, headers: map[string]string{"Origin": corsAllowedOrigin}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			router := newCORSRouter(t, credentialsCORSConfig())

			// when
			w := serveCORS(t, router, http.MethodOptions, tt.path, tt.headers)

			// then
			assert.Equal(t, http.StatusNoContent, w.Code)
		})
	}
}

func Test_NewCORSMiddleware_shouldNotCallHandler_whenPreflightFromAllowedOrigin(t *testing.T) {
	t.Parallel()

	// given
	router := newCORSRouter(t, credentialsCORSConfig())

	// when
	w := serveCORS(t, router, http.MethodOptions, corsTestPath, preflightHeaders(corsAllowedOrigin))

	// then
	assert.Empty(t, w.Body.String())
}

func Test_NewCORSMiddleware_shouldSetPreflightHeaders_whenPreflightFromAllowedOriginWithCredentials(t *testing.T) {
	t.Parallel()

	// given
	router := newCORSRouter(t, credentialsCORSConfig())

	// when
	w := serveCORS(t, router, http.MethodOptions, corsTestPath, preflightHeaders(corsAllowedOrigin2))

	// then
	assert.Equal(t, http.Header{
		"Access-Control-Allow-Origin":      {corsAllowedOrigin2},
		"Access-Control-Allow-Credentials": {"true"},
		"Access-Control-Allow-Methods":     {"GET,PUT"},
		"Access-Control-Allow-Headers":     {"Authorization,X-Token-Delivery"},
		"Vary":                             {"Origin", "Access-Control-Request-Method", "Access-Control-Request-Headers"},
	}, corsHeaders(w))
}

func Test_NewCORSMiddleware_shouldSetPreflightHeaders_whenPreflightFromAllowedOriginWithoutAllowHeaders(t *testing.T) {
	t.Parallel()

	// given
	router := newCORSRouter(t, noCredentialsCORSConfig())

	// when
	w := serveCORS(t, router, http.MethodOptions, corsTestPath, preflightHeaders(corsAllowedOrigin))

	// then
	assert.Equal(t, http.Header{
		"Access-Control-Allow-Origin":  {corsAllowedOrigin},
		"Access-Control-Allow-Methods": {"POST"},
		"Vary":                         {"Origin", "Access-Control-Request-Method", "Access-Control-Request-Headers"},
	}, corsHeaders(w))
}

func Test_NewCORSMiddleware_shouldRespond403_whenPreflightFromDeniedOrigin(t *testing.T) {
	t.Parallel()

	// given
	router := newCORSRouter(t, credentialsCORSConfig())

	// when
	w := serveCORS(t, router, http.MethodOptions, corsTestPath, preflightHeaders(corsDeniedOrigin))

	// then
	assert.Equal(t, http.StatusForbidden, w.Code)
}

func Test_NewCORSMiddleware_shouldNotSetCORSHeaders_whenPreflightFromDeniedOrigin(t *testing.T) {
	t.Parallel()

	// given
	router := newCORSRouter(t, credentialsCORSConfig())

	// when
	w := serveCORS(t, router, http.MethodOptions, corsTestPath, preflightHeaders(corsDeniedOrigin))

	// then
	assert.Empty(t, corsHeaders(w))
}

func Test_NewCORSMiddleware_shouldCallHandler_whenWildcardAndAnyOrigin(t *testing.T) {
	t.Parallel()

	// given
	router := newCORSRouter(t, wildcardCORSConfig())

	// when
	w := serveCORS(t, router, http.MethodGet, corsTestPath, map[string]string{"Origin": corsDeniedOrigin})

	// then
	assert.Equal(t, corsTestHandlerStatus, w.Code)
}

func Test_NewCORSMiddleware_shouldSetSimpleHeaders_whenWildcardAndAnyOrigin(t *testing.T) {
	t.Parallel()

	// given
	router := newCORSRouter(t, wildcardCORSConfig())

	// when
	w := serveCORS(t, router, http.MethodGet, corsTestPath, map[string]string{"Origin": corsDeniedOrigin})

	// then
	assert.Equal(t, http.Header{
		"Access-Control-Allow-Origin": {"*"},
	}, corsHeaders(w))
}

func Test_NewCORSMiddleware_shouldRespond204_whenWildcardAndPreflight(t *testing.T) {
	t.Parallel()

	// given
	router := newCORSRouter(t, wildcardCORSConfig())

	// when
	w := serveCORS(t, router, http.MethodOptions, corsTestPath, preflightHeaders(corsDeniedOrigin))

	// then
	assert.Equal(t, http.StatusNoContent, w.Code)
}

func Test_NewCORSMiddleware_shouldSetPreflightHeaders_whenWildcardAndPreflight(t *testing.T) {
	t.Parallel()

	// given
	router := newCORSRouter(t, wildcardCORSConfig())

	// when
	w := serveCORS(t, router, http.MethodOptions, corsTestPath, preflightHeaders(corsDeniedOrigin))

	// then
	assert.Equal(t, http.Header{
		"Access-Control-Allow-Origin":  {"*"},
		"Access-Control-Allow-Methods": {"GET,PATCH"},
		"Access-Control-Allow-Headers": {"X-Request-Id"},
	}, corsHeaders(w))
}

func Test_NewCORSMiddleware_shouldNotSetCORSHeaders_whenWildcardAndSameOrigin(t *testing.T) {
	t.Parallel()

	// given
	router := newCORSRouter(t, wildcardCORSConfig())

	// when
	w := serveCORS(t, router, http.MethodGet, corsTestPath, map[string]string{"Origin": "https://" + corsTestHost})

	// then
	assert.Empty(t, corsHeaders(w))
}
