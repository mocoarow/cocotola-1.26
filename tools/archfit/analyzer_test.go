package archfit_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/mocoarow/cocotola-1.26/tools/archfit"
)

const libGatewayPkg = "github.com/mocoarow/cocotola-1.26/cocotola-lib/gateway/libgw"

func disabled() archfit.Settings {
	return archfit.Settings{
		RepoMethods:   archfit.Rule{Enabled: false},
		DomainOp:      archfit.Rule{Enabled: false},
		VersionedSave: archfit.Rule{Enabled: false},
		OccRetry:      archfit.Rule{Enabled: false},
		LimitErr:      archfit.Rule{Enabled: false},
	}
}

func only(enable func(s *archfit.Settings)) archfit.Settings {
	s := disabled()
	enable(&s)

	return s
}

func enableRepoMethods(s *archfit.Settings) { s.RepoMethods.Enabled = true }

func runAnalyzer(t *testing.T, a *analysis.Analyzer, pkg string) {
	t.Helper()

	analysistest.Run(t, analysistest.TestData(), a, pkg)
}

func Test_NewAnalyzer_shouldReportRepoMethods_whenRepositoryHasOperationMethod(t *testing.T) {
	t.Parallel()

	// given
	a := archfit.NewAnalyzer(only(enableRepoMethods))

	// when, then
	runAnalyzer(t, a, "repomethodsbad/gateway")
}

func Test_NewAnalyzer_shouldNotReportRepoMethods_whenMethodsAreFindSaveDelete(t *testing.T) {
	t.Parallel()

	// given
	a := archfit.NewAnalyzer(only(enableRepoMethods))

	// when, then
	runAnalyzer(t, a, "repomethodsok/gateway")
}

func Test_NewAnalyzer_shouldNotReportRepoMethods_whenTypeIsNotRepository(t *testing.T) {
	t.Parallel()

	// given
	a := archfit.NewAnalyzer(only(enableRepoMethods))

	// when, then
	runAnalyzer(t, a, "repomethodsnotrepo/gateway")
}

func Test_NewAnalyzer_shouldNotReportRepoMethods_whenPackageIsNotGateway(t *testing.T) {
	t.Parallel()

	// given
	a := archfit.NewAnalyzer(only(enableRepoMethods))

	// when, then
	runAnalyzer(t, a, "repomethodsusecase/usecase")
}

func Test_NewAnalyzer_shouldNotReportRepoMethods_whenPackageIsCocotolaLib(t *testing.T) {
	t.Parallel()

	// given
	a := archfit.NewAnalyzer(only(enableRepoMethods))

	// when, then
	runAnalyzer(t, a, libGatewayPkg)
}

func Test_NewAnalyzer_shouldNotReportRepoMethods_whenRuleIsDisabled(t *testing.T) {
	t.Parallel()

	// given
	a := archfit.NewAnalyzer(disabled())

	// when, then
	runAnalyzer(t, a, "repomethodsdisabled/gateway")
}

func Test_NewAnalyzer_shouldNotPanic_whenVersionedIsNotImported(t *testing.T) {
	t.Parallel()

	// given
	a := archfit.NewAnalyzer(archfit.DefaultSettings())

	// when, then
	runAnalyzer(t, a, "repomethodsnoversioned/gateway")
}

func Test_NewAnalyzer_shouldDisableRule_whenFlagIsFalse(t *testing.T) {
	t.Parallel()

	// given
	a := archfit.NewAnalyzer(archfit.DefaultSettings())
	require.NoError(t, a.Flags.Set(archfit.RuleRepoMethods+".enabled", "false"))

	// when, then
	runAnalyzer(t, a, "repomethodsdisabled/gateway")
}
