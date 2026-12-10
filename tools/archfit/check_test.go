package archfit_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/tools/go/packages"

	"github.com/mocoarow/cocotola-1.26/tools/archfit"
)

func testdataConfig(t *testing.T) *packages.Config {
	t.Helper()

	dir, err := filepath.Abs("testdata")
	require.NoError(t, err)

	return &packages.Config{
		Mode:       packages.LoadAllSyntax,
		Context:    nil,
		Logf:       nil,
		Dir:        dir,
		Env:        append(os.Environ(), "GOPATH="+dir, "GO111MODULE=off", "GOFLAGS=", "GOWORK=off"),
		BuildFlags: nil,
		Fset:       nil,
		ParseFile:  nil,
		Tests:      false,
		Overlay:    nil,
	}
}

func loadTestdata(t *testing.T, pattern string) []*packages.Package {
	t.Helper()

	pkgs, err := packages.Load(testdataConfig(t), pattern)
	require.NoError(t, err)

	return pkgs
}

func Test_Check_shouldReturnError_whenNoPackageMatches(t *testing.T) {
	t.Parallel()

	// given
	a := archfit.NewAnalyzer(archfit.DefaultSettings())

	// when
	_, err := archfit.Check(nil, a)

	// then
	require.ErrorIs(t, err, archfit.ErrLoad)
}

func Test_Check_shouldReturnFindings_whenPackageViolates(t *testing.T) {
	t.Parallel()

	// given
	pkgs := loadTestdata(t, "repomethodsbad/gateway")
	a := archfit.NewAnalyzer(archfit.DefaultSettings())
	const p = "repomethodsbad/gateway."

	// when
	got, err := archfit.Check(pkgs, a)

	// then
	require.NoError(t, err)
	assert.Equal(t, []string{
		archfit.RuleRepoMethods + " " + p + "ListRepository.AddEntry",
		archfit.RuleRepoMethods + " " + p + "ListRepository.DeleteByWorkbookID",
		archfit.RuleVersionedSave + " " + p + "CounterStore.Save",
		archfit.RuleRepoMethods + " " + p + "CounterStore.Increment",
		archfit.RuleVersionedSave + " " + p + "baseStore.Save",
		archfit.RuleRepoMethods + " " + p + "QuestionAPIGateway.Claim",
		archfit.RuleRepoMethods + " " + p + "StatsRepository.IncrementToday",
	}, ruleSubjects(got))
}

func ruleSubjects(fs []archfit.Finding) []string {
	out := make([]string, 0, len(fs))
	for _, f := range fs {
		out = append(out, f.Rule+" "+f.Subject)
	}

	return out
}

func Test_Check_shouldReturnError_whenPackageHasTypeErrors(t *testing.T) {
	t.Parallel()

	// given
	pkgs := loadTestdata(t, "loaderror/gateway")
	a := archfit.NewAnalyzer(archfit.DefaultSettings())

	// when
	_, err := archfit.Check(pkgs, a)

	// then
	require.ErrorIs(t, err, archfit.ErrLoad)
}
