package archfit_test

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mocoarow/cocotola-1.26/tools/archfit"
)

const (
	badPattern = "repomethodsbad/gateway"
	okPattern  = "repomethodsok/gateway"
)

type runResult struct {
	code   int
	stdout string
	stderr string
}

func writeConfig(t *testing.T, content string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "archfit.yml")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))

	return path
}

func runDriver(t *testing.T, args ...string) runResult {
	t.Helper()

	var stdout, stderr bytes.Buffer

	code := archfit.Run(args, testdataConfig(t), &stdout, &stderr)

	return runResult{code: code, stdout: stdout.String(), stderr: stderr.String()}
}

func exceptionsYAML(rule, target string) string {
	return "m:\n  - rule: " + rule + "\n    target: " + target + "\n    reason: legacy\n"
}

func Test_Run_shouldReturnError_whenConfigIsMissing(t *testing.T) {
	t.Parallel()

	// given
	args := []string{"-module=m", badPattern}

	// when
	got := runDriver(t, args...)

	// then
	assert.Equal(t, archfit.ExitError, got.code)
}

func Test_Run_shouldReturnFound_whenFindingIsNotExcepted(t *testing.T) {
	t.Parallel()

	// given
	cfg := writeConfig(t, "")

	// when
	got := runDriver(t, "-config="+cfg, "-module=m", badPattern)

	// then
	assert.Equal(t, archfit.ExitFound, got.code)
}

func Test_Run_shouldPrintFinding_whenFindingIsNotExcepted(t *testing.T) {
	t.Parallel()

	// given
	cfg := writeConfig(t, "")
	file, err := filepath.Abs("testdata/src/repomethodsbad/gateway/gateway.go")
	require.NoError(t, err)

	// when
	got := runDriver(t, "-config="+cfg, "-module=m", badPattern)

	// then
	assert.Regexp(t, "(?m)^"+regexp.QuoteMeta(file+":20:26: "+badPattern+".ListRepository.AddEntry: ")+
		`.* \(repomethods\)$`, got.stdout)
}

func Test_Run_shouldReturnFound_whenExceptionIsUnused(t *testing.T) {
	t.Parallel()

	// given
	cfg := writeConfig(t, exceptionsYAML(archfit.RuleRepoMethods, "example.com/m/gateway.Question"))

	// when
	got := runDriver(t, "-config="+cfg, "-module=m", "-versionedsave.enabled=false", okPattern)

	// then
	assert.Equal(t, archfit.ExitFound, got.code)
}

func Test_Run_shouldPrintUnused_whenExceptionIsUnused(t *testing.T) {
	t.Parallel()

	// given
	cfg := writeConfig(t, exceptionsYAML(archfit.RuleRepoMethods, "example.com/m/gateway.Question"))

	// when
	got := runDriver(t, "-config="+cfg, "-module=m", "-versionedsave.enabled=false", okPattern)

	// then
	assert.Equal(t, cfg+": unused exception repomethods example.com/m/gateway.Question\n", got.stdout)
}

func Test_Run_shouldReturnOK_whenAllFindingsAreExcepted(t *testing.T) {
	t.Parallel()

	// given
	cfg := writeConfig(t, "m:\n"+
		"  - {rule: repomethods, target: repomethodsbad/gateway.ListRepository, reason: legacy}\n"+
		"  - {rule: repomethods, target: repomethodsbad/gateway.CounterStore, reason: legacy}\n"+
		"  - {rule: repomethods, target: repomethodsbad/gateway.QuestionAPIGateway, reason: legacy}\n"+
		"  - {rule: repomethods, target: repomethodsbad/gateway.StatsRepository, reason: legacy}\n"+
		"  - {rule: versionedsave, target: repomethodsbad/gateway.CounterStore, reason: legacy}\n"+
		"  - {rule: versionedsave, target: repomethodsbad/gateway.baseStore, reason: legacy}\n")

	// when
	got := runDriver(t, "-config="+cfg, "-module=m", badPattern)

	// then
	assert.Equal(t, archfit.ExitOK, got.code, got.stdout+got.stderr)
}

func Test_Run_shouldNotReportUnused_whenRuleIsDisabled(t *testing.T) {
	t.Parallel()

	// given
	cfg := writeConfig(t, exceptionsYAML(archfit.RuleRepoMethods, "example.com/m/gateway.Question"))

	// when
	got := runDriver(t, "-config="+cfg, "-module=m", "-repomethods.enabled=false", "-versionedsave.enabled=false", okPattern)

	// then
	assert.Equal(t, archfit.ExitOK, got.code, got.stdout+got.stderr)
}
