package postgrestest_test

import (
	"log/slog"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	libgateway "github.com/mocoarow/cocotola-1.26/cocotola-lib/gateway"
	"github.com/mocoarow/cocotola-1.26/cocotola-lib/gateway/postgrestest"
)

func envOf(values map[string]string) func(string) string {
	return func(key string) string {
		return values[key]
	}
}

func Test_ConfigFromEnv_shouldUseEnvValues_whenEnvIsSet(t *testing.T) {
	t.Parallel()

	// given
	getenv := envOf(map[string]string{
		"TEST_POSTGRES_HOST":     "db.example.internal",
		"TEST_POSTGRES_PORT":     "15432",
		"TEST_POSTGRES_USERNAME": "alice",
		"TEST_POSTGRES_PASSWORD": "secret",
		"TEST_POSTGRES_DATABASE": "sample",
	})

	// when
	cfg, err := postgrestest.ConfigFromEnv(getenv)

	// then
	require.NoError(t, err)
	assert.Equal(t, libgateway.PostgresConfig{
		Username: "alice",
		Password: "secret",
		Host:     "db.example.internal",
		Port:     15432,
		Database: "sample",
		SSLMode:  "disable",
		Params:   nil,
	}, cfg.Postgres)
}

func Test_ConfigFromEnv_shouldUseDebugLevel_whenLogLevelIsDebug(t *testing.T) {
	t.Parallel()

	// given
	getenv := envOf(map[string]string{"TEST_LOG_LEVEL": "DEBUG"})

	// when
	cfg, err := postgrestest.ConfigFromEnv(getenv)

	// then
	require.NoError(t, err)
	assert.Equal(t, slog.LevelDebug, cfg.LogLevel)
}

func Test_ConfigFromEnv_shouldUseInfoLevel_whenLogLevelIsNotSet(t *testing.T) {
	t.Parallel()

	// given
	getenv := envOf(map[string]string{})

	// when
	cfg, err := postgrestest.ConfigFromEnv(getenv)

	// then
	require.NoError(t, err)
	assert.Equal(t, slog.LevelInfo, cfg.LogLevel)
}

func Test_ConfigFromEnv_shouldReturnError_whenPortIsNotNumber(t *testing.T) {
	t.Parallel()

	// given
	getenv := envOf(map[string]string{"TEST_POSTGRES_PORT": "not-a-port"})

	// when
	_, err := postgrestest.ConfigFromEnv(getenv)

	// then
	require.ErrorIs(t, err, strconv.ErrSyntax)
}
