package depallow_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/mocoarow/cocotola-1.26/tools/depallow"
)

func entry(name string) depallow.Entry {
	return depallow.Entry{Ecosystem: "go", Name: name, Maintainer: "org", Reason: "r"}
}

func dep(name string) depallow.Dependency {
	return depallow.Dependency{Ecosystem: "go", Name: name, File: "svc/go.mod"}
}

func Test_Check_shouldReturnNothing_whenEveryDependencyIsRegisteredAndUsed(t *testing.T) {
	t.Parallel()

	// given
	deps := []depallow.Dependency{dep("github.com/google/uuid"), dep("go.opentelemetry.io/otel/sdk")}
	entries := []depallow.Entry{entry("github.com/google/uuid"), entry("go.opentelemetry.io/")}

	// when
	got := depallow.Check(deps, entries, "deps-allow.json")

	// then
	assert.Empty(t, got)
}

func Test_Check_shouldReportUnregistered_whenDependencyHasNoEntry(t *testing.T) {
	t.Parallel()

	// given
	deps := []depallow.Dependency{dep("github.com/new/lib")}

	// when
	got := depallow.Check(deps, nil, "deps-allow.json")

	// then
	assert.Equal(t, []string{"svc/go.mod: go github.com/new/lib is not registered in deps-allow.json"}, lines(got))
}

func Test_Check_shouldReportOnce_whenSameDependencyAppearsTwiceInOneFile(t *testing.T) {
	t.Parallel()

	// given
	deps := []depallow.Dependency{dep("github.com/new/lib"), dep("github.com/new/lib")}

	// when
	got := depallow.Check(deps, nil, "deps-allow.json")

	// then
	assert.Len(t, got, 1)
}

func Test_Check_shouldReportStale_whenEntryIsUsedNowhere(t *testing.T) {
	t.Parallel()

	// given
	entries := []depallow.Entry{entry("github.com/old/lib")}

	// when
	got := depallow.Check(nil, entries, "deps-allow.json")

	// then
	assert.Equal(t, []string{"deps-allow.json: go github.com/old/lib is registered but not used"}, lines(got))
}

func Test_Check_shouldNotMatchPrefix_whenNameOnlyStartsWithPrefixWithoutSlash(t *testing.T) {
	t.Parallel()

	// given
	deps := []depallow.Dependency{dep("go.opentelemetry.io.evil/x")}
	entries := []depallow.Entry{entry("go.opentelemetry.io/")}

	// when
	got := depallow.Check(deps, entries, "deps-allow.json")

	// then
	assert.Equal(t, []string{
		"svc/go.mod: go go.opentelemetry.io.evil/x is not registered in deps-allow.json",
		"deps-allow.json: go go.opentelemetry.io/ is registered but not used",
	}, lines(got))
}

func Test_Check_shouldNotMatchExact_whenNameOnlyStartsWithEntryName(t *testing.T) {
	t.Parallel()

	// given
	deps := []depallow.Dependency{dep("github.com/google/uuidx")}
	entries := []depallow.Entry{entry("github.com/google/uuid")}

	// when
	got := depallow.Check(deps, entries, "deps-allow.json")

	// then
	assert.Equal(t, []string{
		"svc/go.mod: go github.com/google/uuidx is not registered in deps-allow.json",
		"deps-allow.json: go github.com/google/uuid is registered but not used",
	}, lines(got))
}

func Test_Check_shouldNotMatch_whenEcosystemDiffers(t *testing.T) {
	t.Parallel()

	// given
	deps := []depallow.Dependency{{Ecosystem: "npm", Name: "left-pad", File: "package.json"}}
	entries := []depallow.Entry{entry("left-pad")}

	// when
	got := depallow.Check(deps, entries, "deps-allow.json")

	// then
	assert.Equal(t, []string{
		"package.json: npm left-pad is not registered in deps-allow.json",
		"deps-allow.json: go left-pad is registered but not used",
	}, lines(got))
}

func lines(vs []depallow.Violation) []string {
	out := make([]string, 0, len(vs))
	for _, v := range vs {
		out = append(out, v.String())
	}

	return out
}
