package telemetry_test

import (
	"context"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/baggage"

	"github.com/mocoarow/cocotola-1.26/cocotola-lib/telemetry"
)

func Test_AddBaggageMembers_shouldAddMember_whenSingleValueProvided(t *testing.T) {
	t.Parallel()

	// given
	ctx := context.Background()
	logger := slog.Default()
	values := map[string]string{"key1": "value1"}

	// when
	ctx = telemetry.AddBaggageMembers(ctx, values, logger)

	// then
	bag := baggage.FromContext(ctx)
	member := bag.Member("key1")
	require.Equal(t, "value1", member.Value())
}

func Test_AddBaggageMembers_shouldAddAllMembers_whenMultipleValuesProvided(t *testing.T) {
	t.Parallel()

	// given
	ctx := context.Background()
	logger := slog.Default()
	values := map[string]string{"k1": "v1", "k2": "v2"}

	// when
	ctx = telemetry.AddBaggageMembers(ctx, values, logger)

	// then
	bag := baggage.FromContext(ctx)
	require.Equal(t, "v1", bag.Member("k1").Value())
	require.Equal(t, "v2", bag.Member("k2").Value())
}

func Test_AddBaggageMembers_shouldSkipInvalidKey_whenKeyContainsInvalidChars(t *testing.T) {
	t.Parallel()

	// given
	ctx := context.Background()
	logger := slog.Default()
	values := map[string]string{
		"valid-key":   "value1",
		"invalid key": "value2",
	}

	// when
	ctx = telemetry.AddBaggageMembers(ctx, values, logger)

	// then
	bag := baggage.FromContext(ctx)
	require.Equal(t, "value1", bag.Member("valid-key").Value())
	require.Empty(t, bag.Member("invalid key").Value(), "expected invalid key to be skipped")
}

func Test_AddBaggageMembers_shouldReturnOriginalContext_whenEmptyValues(t *testing.T) {
	t.Parallel()

	// given
	ctx := context.Background()
	logger := slog.Default()
	values := map[string]string{}

	// when
	newCtx := telemetry.AddBaggageMembers(ctx, values, logger)

	// then
	bag := baggage.FromContext(newCtx)
	require.Empty(t, bag.Members(), "expected no baggage members")
}
