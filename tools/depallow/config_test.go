package depallow_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mocoarow/cocotola-1.26/tools/depallow"
)

func Test_ParseConfig_shouldReturnEntries_whenConfigIsValid(t *testing.T) {
	t.Parallel()

	// given
	data := []byte(`[{"ecosystem":"go","name":"github.com/google/uuid","maintainer":"org","reason":"UUID generation"}]`)

	// when
	got, err := depallow.ParseConfig(data)

	// then
	require.NoError(t, err)
	assert.Equal(t, []depallow.Entry{{Ecosystem: "go", Name: "github.com/google/uuid", Maintainer: "org", Reason: "UUID generation"}}, got)
}

func Test_ParseConfig_shouldReturnErrInvalidJSON_whenDataIsNotJSON(t *testing.T) {
	t.Parallel()

	// given
	data := []byte(`not json`)

	// when
	_, err := depallow.ParseConfig(data)

	// then
	require.ErrorIs(t, err, depallow.ErrInvalidJSON)
}

func Test_ParseConfig_shouldReturnErrEmptyReason_whenReasonIsEmpty(t *testing.T) {
	t.Parallel()

	// given
	data := []byte(`[{"ecosystem":"go","name":"a/b","maintainer":"org","reason":" "}]`)

	// when
	_, err := depallow.ParseConfig(data)

	// then
	require.ErrorIs(t, err, depallow.ErrEmptyReason)
}

func Test_ParseConfig_shouldReturnErrInvalidMaintainer_whenMaintainerIsUnknown(t *testing.T) {
	t.Parallel()

	// given
	data := []byte(`[{"ecosystem":"go","name":"a/b","maintainer":"company","reason":"r"}]`)

	// when
	_, err := depallow.ParseConfig(data)

	// then
	require.ErrorIs(t, err, depallow.ErrInvalidMaintainer)
}

func Test_ParseConfig_shouldReturnErrInvalidEcosystem_whenEcosystemIsUnknown(t *testing.T) {
	t.Parallel()

	// given
	data := []byte(`[{"ecosystem":"pip","name":"a/b","maintainer":"org","reason":"r"}]`)

	// when
	_, err := depallow.ParseConfig(data)

	// then
	require.ErrorIs(t, err, depallow.ErrInvalidEcosystem)
}

func Test_ParseConfig_shouldReturnErrEmptyName_whenNameIsEmpty(t *testing.T) {
	t.Parallel()

	// given
	data := []byte(`[{"ecosystem":"go","name":"","maintainer":"org","reason":"r"}]`)

	// when
	_, err := depallow.ParseConfig(data)

	// then
	require.ErrorIs(t, err, depallow.ErrEmptyName)
}

func Test_ParseConfig_shouldReturnErrDuplicateEntry_whenSameEcosystemAndNameAppearTwice(t *testing.T) {
	t.Parallel()

	// given
	data := []byte(`[
		{"ecosystem":"go","name":"a/b","maintainer":"org","reason":"r"},
		{"ecosystem":"go","name":"a/b","maintainer":"org","reason":"r"}
	]`)

	// when
	_, err := depallow.ParseConfig(data)

	// then
	require.ErrorIs(t, err, depallow.ErrDuplicateEntry)
}

func Test_ParseConfig_shouldReturnErrTooBroadPrefix_whenPrefixCoversStrangers(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		ecosystem string
		prefix    string
	}{
		{name: "go shared host", ecosystem: "go", prefix: "github.com/"},
		{name: "go gitlab host", ecosystem: "go", prefix: "gitlab.com/"},
		{name: "go no host", ecosystem: "go", prefix: "golang/"},
		{name: "go only slash", ecosystem: "go", prefix: "/"},
		{name: "npm bare slash", ecosystem: "npm", prefix: "/"},
		{name: "npm at only", ecosystem: "npm", prefix: "@/"},
		{name: "npm owner without at", ecosystem: "npm", prefix: "types/"},
		{name: "actions empty owner", ecosystem: "github-actions", prefix: "/"},
		{name: "actions owner and repo", ecosystem: "github-actions", prefix: "actions/checkout/"},
		{name: "aqua empty owner", ecosystem: "aqua", prefix: "/"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			data := []byte(`[{"ecosystem":"` + tt.ecosystem + `","name":"` + tt.prefix + `","maintainer":"org","reason":"r"}]`)

			// when
			_, err := depallow.ParseConfig(data)

			// then
			require.ErrorIs(t, err, depallow.ErrTooBroadPrefix)
		})
	}
}

func Test_ParseConfig_shouldReturnEntries_whenPrefixIsScopedToOwner(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		ecosystem string
		prefix    string
	}{
		{name: "go owner", ecosystem: "go", prefix: "github.com/mocoarow/"},
		{name: "go vanity domain", ecosystem: "go", prefix: "go.opentelemetry.io/"},
		{name: "go subpath", ecosystem: "go", prefix: "golang.org/x/"},
		{name: "npm scope", ecosystem: "npm", prefix: "@opentelemetry/"},
		{name: "actions owner", ecosystem: "github-actions", prefix: "actions/"},
		{name: "aqua owner", ecosystem: "aqua", prefix: "aquasecurity/"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			data := []byte(`[{"ecosystem":"` + tt.ecosystem + `","name":"` + tt.prefix + `","maintainer":"org","reason":"r"}]`)

			// when
			got, err := depallow.ParseConfig(data)

			// then
			require.NoError(t, err)
			assert.Len(t, got, 1)
		})
	}
}
