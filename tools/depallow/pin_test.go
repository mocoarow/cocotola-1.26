package depallow_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mocoarow/cocotola-1.26/tools/depallow"
)

const pinnedSHA = "3d3c42e5aac5ba805825da76410c181273ba90b1"

func Test_CheckPins_shouldReportTag_whenUsesIsNotPinnedToSHA(t *testing.T) {
	t.Parallel()

	// given
	data := []byte("jobs:\n  a:\n    steps:\n      - uses: actions/checkout@v4\n")

	// when
	got := depallow.CheckPins(".github/workflows/ci.yml", data)

	// then
	assert.Equal(t, []string{".github/workflows/ci.yml: github-actions actions/checkout@v4 is not pinned to a full commit SHA"}, lines(got))
}

func Test_CheckPins_shouldReportShortSHA_whenUsesHasAbbreviatedSHA(t *testing.T) {
	t.Parallel()

	// given
	data := []byte("      - uses: actions/checkout@3d3c42e\n")

	// when
	got := depallow.CheckPins(".github/workflows/ci.yml", data)

	// then
	assert.Equal(t, []string{".github/workflows/ci.yml: github-actions actions/checkout@3d3c42e is not pinned to a full commit SHA"}, lines(got))
}

func Test_CheckPins_shouldReportMissingRef_whenUsesHasNoAt(t *testing.T) {
	t.Parallel()

	// given
	data := []byte("      - uses: actions/checkout\n")

	// when
	got := depallow.CheckPins(".github/workflows/ci.yml", data)

	// then
	assert.Equal(t, []string{".github/workflows/ci.yml: github-actions actions/checkout is not pinned to a full commit SHA"}, lines(got))
}

func Test_CheckPins_shouldReportUppercaseSHA_whenHexIsNotLowercase(t *testing.T) {
	t.Parallel()

	// given
	data := []byte("      - uses: actions/checkout@3D3C42E5AAC5BA805825DA76410C181273BA90B1\n")

	// when
	got := depallow.CheckPins(".github/workflows/ci.yml", data)

	// then
	assert.Equal(t, []string{".github/workflows/ci.yml: github-actions actions/checkout@3D3C42E5AAC5BA805825DA76410C181273BA90B1 is not pinned to a full commit SHA"}, lines(got))
}

func Test_CheckPins_shouldReturnNothing_whenUsesIsPinnedToFullSHA(t *testing.T) {
	t.Parallel()

	// given
	data := []byte("      - uses: actions/checkout@" + pinnedSHA + " # v7.0.1\n")

	// when
	got := depallow.CheckPins(".github/workflows/ci.yml", data)

	// then
	assert.Empty(t, got)
}

func Test_CheckPins_shouldReturnNothing_whenUsesIsLocal(t *testing.T) {
	t.Parallel()

	// given
	data := []byte("      - uses: ./.github/actions/setup\n")

	// when
	got := depallow.CheckPins(".github/workflows/ci.yml", data)

	// then
	assert.Empty(t, got)
}

func Test_CheckPins_shouldReturnNothing_whenUsesIsDockerImage(t *testing.T) {
	t.Parallel()

	// given
	data := []byte("      - uses: docker://alpine:3.20\n")

	// when
	got := depallow.CheckPins(".github/workflows/ci.yml", data)

	// then
	assert.Empty(t, got)
}

func Test_Verify_shouldReportUnpinned_whenWorkflowUsesTag(t *testing.T) {
	t.Parallel()

	// given
	root := t.TempDir()
	writeFile(t, root, "deps-allow.json", `[{"ecosystem":"github-actions","name":"actions/checkout","maintainer":"org","reason":"r"}]`)
	writeFile(t, root, ".github/workflows/ci.yml", "jobs:\n  a:\n    steps:\n      - uses: actions/checkout@v4\n")

	// when
	got, err := depallow.Verify(root, "deps-allow.json", []string{".github/workflows/ci.yml"})

	// then
	require.NoError(t, err)
	assert.Equal(t, []string{".github/workflows/ci.yml: github-actions actions/checkout@v4 is not pinned to a full commit SHA"}, lines(got))
}
