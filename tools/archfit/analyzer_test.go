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

func Test_NewAnalyzer_shouldDisableRule_whenFlagIsFalse(t *testing.T) {
	t.Parallel()

	// given
	a := archfit.NewAnalyzer(only(enableRepoMethods))
	require.NoError(t, a.Flags.Set(archfit.RuleRepoMethods+".enabled", "false"))

	// when, then
	runAnalyzer(t, a, "repomethodsdisabled/gateway")
}

func enableDomainOp(s *archfit.Settings) { s.DomainOp.Enabled = true }

func Test_NewAnalyzer_shouldReportDomainOp_whenGatewayCallsDomainMutator(t *testing.T) {
	t.Parallel()

	// given
	a := archfit.NewAnalyzer(only(enableDomainOp))

	// when, then
	runAnalyzer(t, a, "domainopbad/gateway")
}

func Test_NewAnalyzer_shouldNotReportDomainOp_whenMethodIsNotMutator(t *testing.T) {
	t.Parallel()

	// given
	a := archfit.NewAnalyzer(only(enableDomainOp))

	// when, then
	runAnalyzer(t, a, "domainopok/gateway")
}

func Test_NewAnalyzer_shouldNotReportDomainOp_whenCalleeIsNotDomain(t *testing.T) {
	t.Parallel()

	// given
	a := archfit.NewAnalyzer(only(enableDomainOp))

	// when, then
	runAnalyzer(t, a, "domainopnotdomain/gateway")
}

func Test_NewAnalyzer_shouldNotReportDomainOp_whenPackageIsNotGateway(t *testing.T) {
	t.Parallel()

	// given
	a := archfit.NewAnalyzer(only(enableDomainOp))

	// when, then
	runAnalyzer(t, a, "domainopusecase/usecase")
}

func Test_NewAnalyzer_shouldNotReportDomainOp_whenRuleIsDisabled(t *testing.T) {
	t.Parallel()

	// given
	a := archfit.NewAnalyzer(disabled())

	// when, then
	runAnalyzer(t, a, "domainopdisabled/gateway")
}

func enableVersionedSave(s *archfit.Settings) { s.VersionedSave.Enabled = true }

func Test_NewAnalyzer_shouldReportVersionedSave_whenSaveTakesNonAggregate(t *testing.T) {
	t.Parallel()

	// given
	a := archfit.NewAnalyzer(only(enableVersionedSave))

	// when, then
	runAnalyzer(t, a, "versionedsavenonagg/gateway")
}

func Test_NewAnalyzer_shouldReportVersionedSave_whenSaveDoesNotReachSaveVersioned(t *testing.T) {
	t.Parallel()

	// given
	a := archfit.NewAnalyzer(only(enableVersionedSave))

	// when, then
	runAnalyzer(t, a, "versionedsavemissing/gateway")
}

func Test_NewAnalyzer_shouldNotReportVersionedSave_whenSaveCallsSaveVersioned(t *testing.T) {
	t.Parallel()

	// given
	a := archfit.NewAnalyzer(only(enableVersionedSave))

	// when, then
	runAnalyzer(t, a, "versionedsavedirect/gateway")
}

func Test_NewAnalyzer_shouldNotReportVersionedSave_whenGenericHelperCallsSaveVersioned(t *testing.T) {
	t.Parallel()

	// given
	a := archfit.NewAnalyzer(only(enableVersionedSave))

	// when, then
	runAnalyzer(t, a, "versionedsavehelper/gateway")
}

func Test_NewAnalyzer_shouldTerminate_whenHelpersRecurse(t *testing.T) {
	t.Parallel()

	// given
	a := archfit.NewAnalyzer(only(enableVersionedSave))

	// when, then
	runAnalyzer(t, a, "versionedsaverecursive/gateway")
}

func Test_NewAnalyzer_shouldNotReportVersionedSave_whenRuleIsDisabled(t *testing.T) {
	t.Parallel()

	// given
	a := archfit.NewAnalyzer(disabled())

	// when, then
	runAnalyzer(t, a, "versionedsavedisabled/gateway")
}

func enableOccRetry(s *archfit.Settings) { s.OccRetry.Enabled = true }

func Test_NewAnalyzer_shouldReportOccRetry_whenFindAndSaveWithoutRetry(t *testing.T) {
	t.Parallel()

	// given
	a := archfit.NewAnalyzer(only(enableOccRetry))

	// when, then
	runAnalyzer(t, a, "occretrydirect/usecase")
}

func Test_NewAnalyzer_shouldReportOccRetry_whenFindAndSaveAreInSeparateMethods(t *testing.T) {
	t.Parallel()

	// given
	a := archfit.NewAnalyzer(only(enableOccRetry))

	// when, then
	runAnalyzer(t, a, "occretrysplit/usecase")
}

func Test_NewAnalyzer_shouldReportOccRetry_whenFindReturnsSlice(t *testing.T) {
	t.Parallel()

	// given
	a := archfit.NewAnalyzer(only(enableOccRetry))

	// when, then
	runAnalyzer(t, a, "occretryslice/usecase")
}

func Test_NewAnalyzer_shouldReportOccRetryOnce_whenSaveIsReachedByTwoPaths(t *testing.T) {
	t.Parallel()

	// given
	a := archfit.NewAnalyzer(only(enableOccRetry))

	// when, then
	runAnalyzer(t, a, "occretrymultipath/usecase")
}

func Test_NewAnalyzer_shouldNotReportOccRetry_whenSaveIsInsideRetry(t *testing.T) {
	t.Parallel()

	// given
	a := archfit.NewAnalyzer(only(enableOccRetry))

	// when, then
	runAnalyzer(t, a, "occretryok/usecase")
}

func Test_NewAnalyzer_shouldNotReportOccRetry_whenHelperIsCalledInsideRetry(t *testing.T) {
	t.Parallel()

	// given
	a := archfit.NewAnalyzer(only(enableOccRetry))

	// when, then
	runAnalyzer(t, a, "occretryhelperinretry/usecase")
}

func Test_NewAnalyzer_shouldNotReportOccRetry_whenSavedAggregateWasNotFound(t *testing.T) {
	t.Parallel()

	// given
	a := archfit.NewAnalyzer(only(enableOccRetry))

	// when, then
	runAnalyzer(t, a, "occretryotheragg/usecase")
}

func Test_NewAnalyzer_shouldTerminate_whenUsecaseFunctionsRecurse(t *testing.T) {
	t.Parallel()

	// given
	a := archfit.NewAnalyzer(only(enableOccRetry))

	// when, then
	runAnalyzer(t, a, "occretryrecursive/usecase")
}

func Test_NewAnalyzer_shouldNotReportOccRetry_whenRuleIsDisabled(t *testing.T) {
	t.Parallel()

	// given
	a := archfit.NewAnalyzer(disabled())

	// when, then
	runAnalyzer(t, a, "occretrydisabled/usecase")
}

func Test_NewAnalyzer_shouldNotReportOccRetry_whenPackageIsNotUsecase(t *testing.T) {
	t.Parallel()

	// given
	a := archfit.NewAnalyzer(only(enableOccRetry))

	// when, then
	runAnalyzer(t, a, "occretrynotusecase/initialize")
}

func Test_NewAnalyzer_shouldReportOccRetry_whenRetryIsNotOcc(t *testing.T) {
	t.Parallel()

	// given
	a := archfit.NewAnalyzer(only(enableOccRetry))

	// when, then
	runAnalyzer(t, a, "occretrynotocc/usecase")
}

func Test_NewAnalyzer_shouldReportOccRetry_whenGenericHelperFindsAndSaves(t *testing.T) {
	t.Parallel()

	// given
	a := archfit.NewAnalyzer(only(enableOccRetry))

	// when, then
	runAnalyzer(t, a, "occretrygeneric/usecase")
}

func Test_NewAnalyzer_shouldReportOccRetry_whenSaveIsAfterRetry(t *testing.T) {
	t.Parallel()

	// given
	a := archfit.NewAnalyzer(only(enableOccRetry))

	// when, then
	runAnalyzer(t, a, "occretrysaveafterretry/usecase")
}

func Test_NewAnalyzer_shouldNotReportOccRetry_whenGenericRepositoryIsInstantiatedWithOtherAggregate(t *testing.T) {
	t.Parallel()

	// given
	a := archfit.NewAnalyzer(only(enableOccRetry))

	// when, then
	runAnalyzer(t, a, "occretrygenericotheragg/usecase")
}

func enableLimitErr(s *archfit.Settings) { s.LimitErr.Enabled = true }

func Test_NewAnalyzer_shouldReportLimitErr_whenUsecaseReturnsLimitSentinel(t *testing.T) {
	t.Parallel()

	// given
	a := archfit.NewAnalyzer(only(enableLimitErr))

	// when, then
	runAnalyzer(t, a, "limiterrbad/usecase")
}

func Test_NewAnalyzer_shouldReportLimitErr_whenUsecaseWrapsDuplicateSentinel(t *testing.T) {
	t.Parallel()

	// given
	a := archfit.NewAnalyzer(only(enableLimitErr))

	// when, then
	runAnalyzer(t, a, "limiterrwrapped/usecase")
}

func Test_NewAnalyzer_shouldNotReportLimitErr_whenSentinelIsNotLimit(t *testing.T) {
	t.Parallel()

	// given
	a := archfit.NewAnalyzer(only(enableLimitErr))

	// when, then
	runAnalyzer(t, a, "limiterrok/usecase")
}

func Test_NewAnalyzer_shouldNotReportLimitErr_whenErrorComesFromAggregate(t *testing.T) {
	t.Parallel()

	// given
	a := archfit.NewAnalyzer(only(enableLimitErr))

	// when, then
	runAnalyzer(t, a, "limiterraggregate/usecase")
}

func Test_NewAnalyzer_shouldNotReportLimitErr_whenSentinelIsNotDomain(t *testing.T) {
	t.Parallel()

	// given
	a := archfit.NewAnalyzer(only(enableLimitErr))

	// when, then
	runAnalyzer(t, a, "limiterrnotdomain/usecase")
}

func Test_NewAnalyzer_shouldNotReportLimitErr_whenPackageIsNotUsecase(t *testing.T) {
	t.Parallel()

	// given
	a := archfit.NewAnalyzer(only(enableLimitErr))

	// when, then
	runAnalyzer(t, a, "limiterrnotusecase/gateway")
}

func Test_NewAnalyzer_shouldNotReportLimitErr_whenRuleIsDisabled(t *testing.T) {
	t.Parallel()

	// given
	a := archfit.NewAnalyzer(disabled())

	// when, then
	runAnalyzer(t, a, "limiterrdisabled/usecase")
}

func Test_NewAnalyzer_shouldNotReportLimitErr_whenNameDoesNotStartWithErr(t *testing.T) {
	t.Parallel()

	// given
	a := archfit.NewAnalyzer(only(enableLimitErr))

	// when, then
	runAnalyzer(t, a, "limiterrnoprefix/usecase")
}

func Test_NewAnalyzer_shouldReportLimitErr_whenUsecaseReturnsExceedSentinel(t *testing.T) {
	t.Parallel()

	// given
	a := archfit.NewAnalyzer(only(enableLimitErr))

	// when, then
	runAnalyzer(t, a, "limiterrexceed/usecase")
}

func Test_NewAnalyzer_shouldNotReportLimitErr_whenSentinelIsField(t *testing.T) {
	t.Parallel()

	// given
	a := archfit.NewAnalyzer(only(enableLimitErr))

	// when, then
	runAnalyzer(t, a, "limiterrfield/usecase")
}
