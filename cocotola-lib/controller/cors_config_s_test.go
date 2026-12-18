package controller_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/mocoarow/cocotola-1.26/cocotola-lib/controller"
)

func Test_NewCORSMiddleware_shouldReturnError_whenWildcardWithCredentials(t *testing.T) {
	t.Parallel()

	// given
	cfg := &controller.CORSConfig{
		AllowOrigins:     "*",
		AllowMethods:     "GET",
		AllowHeaders:     "",
		AllowCredentials: true,
	}

	// when
	_, err := controller.NewCORSMiddleware(cfg)

	// then
	require.ErrorIs(t, err, controller.ErrCORSCredentialsWithWildcard)
}

func Test_NewCORSMiddleware_shouldReturnError_whenWildcardMixedWithOtherOrigins(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name             string
		allowOrigins     string
		allowCredentials bool
	}{
		{name: "wildcard first", allowOrigins: "*,https://example.com", allowCredentials: false},
		{name: "wildcard last", allowOrigins: "https://example.com, *", allowCredentials: false},
		{name: "duplicated wildcard", allowOrigins: "*,*", allowCredentials: false},
		{name: "wildcard first with credentials", allowOrigins: "*,https://example.com", allowCredentials: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			cfg := &controller.CORSConfig{
				AllowOrigins:     tt.allowOrigins,
				AllowMethods:     "GET",
				AllowHeaders:     "Content-Type",
				AllowCredentials: tt.allowCredentials,
			}

			// when
			_, err := controller.NewCORSMiddleware(cfg)

			// then
			require.ErrorIs(t, err, controller.ErrCORSWildcardMixedWithOrigins)
		})
	}
}

func Test_NewCORSMiddleware_shouldReturnError_whenNoAllowOrigins(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		allowOrigins string
	}{
		{name: "empty", allowOrigins: ""},
		{name: "only separators", allowOrigins: " , ,"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			cfg := &controller.CORSConfig{
				AllowOrigins:     tt.allowOrigins,
				AllowMethods:     "GET",
				AllowHeaders:     "Content-Type",
				AllowCredentials: false,
			}

			// when
			_, err := controller.NewCORSMiddleware(cfg)

			// then
			require.ErrorIs(t, err, controller.ErrCORSNoAllowOrigins)
		})
	}
}

func Test_NewCORSMiddleware_shouldReturnError_whenOriginIsInvalid(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		allowOrigins string
	}{
		{name: "host only", allowOrigins: "app.cocotola.test"},
		{name: "subdomain wildcard without scheme", allowOrigins: "*.cocotola.test"},
		{name: "subdomain wildcard with scheme", allowOrigins: "https://*.cocotola.test"},
		{name: "regular expression", allowOrigins: `/https://.*\.cocotola\.test/`},
		{name: "websocket scheme", allowOrigins: "wss://app.cocotola.test"},
		{name: "second entry", allowOrigins: "https://app.cocotola.test,app.cocotola.test"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			cfg := &controller.CORSConfig{
				AllowOrigins:     tt.allowOrigins,
				AllowMethods:     "GET",
				AllowHeaders:     "Content-Type",
				AllowCredentials: true,
			}

			// when
			_, err := controller.NewCORSMiddleware(cfg)

			// then
			require.ErrorIs(t, err, controller.ErrCORSInvalidOrigin)
		})
	}
}
