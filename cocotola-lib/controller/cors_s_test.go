package controller_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/mocoarow/cocotola-1.26/cocotola-lib/controller"
)

func Test_InitCORS_shouldReturnAllowAllOrigins_whenWildcardWithoutCredentials(t *testing.T) {
	t.Parallel()

	// given
	cfg := &controller.CORSConfig{
		AllowOrigins:     "*",
		AllowMethods:     "GET,POST",
		AllowHeaders:     "Content-Type",
		AllowCredentials: false,
	}

	// when
	result, err := controller.InitCORS(cfg)

	// then
	require.NoError(t, err)
	require.True(t, result.AllowAllOrigins, "expected AllowAllOrigins to be true")
	require.Empty(t, result.AllowOrigins)
}

func Test_InitCORS_shouldReturnError_whenWildcardWithCredentials(t *testing.T) {
	t.Parallel()

	// given
	cfg := &controller.CORSConfig{
		AllowOrigins:     "*",
		AllowMethods:     "GET",
		AllowHeaders:     "",
		AllowCredentials: true,
	}

	// when
	_, err := controller.InitCORS(cfg)

	// then
	require.ErrorIs(t, err, controller.ErrCORSCredentialsWithWildcard)
}

func Test_InitCORS_shouldReturnError_whenWildcardMixedWithOtherOrigins(t *testing.T) {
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
			_, err := controller.InitCORS(cfg)

			// then
			require.ErrorIs(t, err, controller.ErrCORSWildcardMixedWithOrigins)
		})
	}
}

func Test_InitCORS_shouldReturnSpecificOrigins_whenNotWildcard(t *testing.T) {
	t.Parallel()

	// given
	cfg := &controller.CORSConfig{
		AllowOrigins:     "http://localhost:3000,http://example.com",
		AllowMethods:     "GET,POST,PUT",
		AllowHeaders:     "Authorization,Content-Type",
		AllowCredentials: true,
	}

	// when
	result, err := controller.InitCORS(cfg)

	// then
	require.NoError(t, err)
	require.False(t, result.AllowAllOrigins, "expected AllowAllOrigins to be false")
	require.Equal(t, []string{"http://localhost:3000", "http://example.com"}, result.AllowOrigins)
	require.True(t, result.AllowCredentials, "expected AllowCredentials to be true")
	require.Len(t, result.AllowMethods, 3)
	require.Len(t, result.AllowHeaders, 2)
}
