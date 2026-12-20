package main_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	main "github.com/mocoarow/cocotola-1.26/cocotola-auth"
	libgateway "github.com/mocoarow/cocotola-1.26/cocotola-lib/gateway"
)

func setRequiredEnv(t *testing.T) {
	t.Helper()

	t.Setenv("AUTH_SIGNING_KEY", strings.Repeat("s", 32))
	t.Setenv("AUTH_API_KEY", strings.Repeat("k", 32))
	t.Setenv("AUTH_SUPABASE_JWKS_URL", "http://localhost/jwks.json")
	t.Setenv("AUTH_POSTGRES_USERNAME", "username")
	t.Setenv("AUTH_POSTGRES_PASSWORD", "password")
}

func Test_run_shouldReturnExitCode1_whenLogInitializationFails(t *testing.T) {
	// given
	setRequiredEnv(t)
	t.Setenv("LOG_EXPORTER", "otlphttp")
	t.Setenv("LOG_OTLP_ENDPOINT", "localhost:invalid")
	// Stops run before it reaches the database if log initialization succeeds.
	t.Setenv("TRACE_EXPORTER", "google")
	t.Setenv("TRACE_GOOGLE_PROJECT_ID", "")

	// when
	exitCode, err := main.Run()

	// then
	require.ErrorContains(t, err, "init log")
	assert.Equal(t, 1, exitCode)
}

func Test_run_shouldReturnExitCode1_whenTraceInitializationFails(t *testing.T) {
	// given
	setRequiredEnv(t)
	t.Setenv("LOG_EXPORTER", "none")
	t.Setenv("TRACE_EXPORTER", "google")
	t.Setenv("TRACE_GOOGLE_PROJECT_ID", "")

	// when
	exitCode, err := main.Run()

	// then
	require.ErrorIs(t, err, libgateway.ErrGoogleTraceProjectIDRequired)
	assert.Equal(t, 1, exitCode)
}
