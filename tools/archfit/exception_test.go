package archfit_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mocoarow/cocotola-1.26/tools/archfit"
)

const (
	pkgGateway = "example.com/m/gateway"
	subjQuest  = pkgGateway + ".Question"
	subjRepo   = pkgGateway + ".QuestionRepository.Create"
)

func Test_LoadExceptions_shouldReturnExceptionsOfModule(t *testing.T) {
	t.Parallel()

	// given
	src := `
cocotola-question:
  - rule: repomethods
    target: example.com/m/gateway.Question
    reason: legacy
other:
  - rule: limiterr
    target: example.com/o.X
    reason: legacy
`

	// when
	got, err := archfit.LoadExceptions(strings.NewReader(src), "cocotola-question")

	// then
	require.NoError(t, err)
	assert.Equal(t, []archfit.Exception{
		{Rule: archfit.RuleRepoMethods, Target: subjQuest, Reason: "legacy"},
	}, got)
}

func Test_LoadExceptions_shouldReturnEmpty_whenModuleIsMissing(t *testing.T) {
	t.Parallel()

	// given
	src := "other:\n  - rule: limiterr\n    target: " + subjQuest + "\n    reason: legacy\n"

	// when
	got, err := archfit.LoadExceptions(strings.NewReader(src), "cocotola-question")

	// then
	require.NoError(t, err)
	assert.Empty(t, got)
}

func Test_LoadExceptions_shouldReturnErrInvalidExceptions_whenReasonIsEmpty(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		reason string
	}{
		{name: "empty", reason: `""`},
		{name: "whitespace only", reason: `"  "`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			src := "m:\n  - rule: repomethods\n    target: " + subjQuest + "\n    reason: " + tt.reason + "\n"

			// when
			_, err := archfit.LoadExceptions(strings.NewReader(src), "m")

			// then
			require.ErrorIs(t, err, archfit.ErrInvalidExceptions)
		})
	}
}

func Test_LoadExceptions_shouldReturnErrInvalidExceptions_whenRuleIsUnknown(t *testing.T) {
	t.Parallel()

	// given
	src := "other:\n  - rule: nosuchrule\n    target: x.Y\n    reason: legacy\n"

	// when
	_, err := archfit.LoadExceptions(strings.NewReader(src), "m")

	// then
	require.ErrorIs(t, err, archfit.ErrInvalidExceptions)
}

func Test_LoadExceptions_shouldReturnErrInvalidExceptions_whenTargetIsNotDeclaration(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		target string
	}{
		{name: "empty", target: `""`},
		{name: "whitespace only", target: `"  "`},
		{name: "package path only", target: pkgGateway},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			src := "m:\n  - rule: repomethods\n    target: " + tt.target + "\n    reason: legacy\n"

			// when
			_, err := archfit.LoadExceptions(strings.NewReader(src), "m")

			// then
			require.ErrorIs(t, err, archfit.ErrInvalidExceptions)
		})
	}
}

func Test_LoadExceptions_shouldReturnEmpty_whenFileIsEmpty(t *testing.T) {
	t.Parallel()

	// given
	src := ""

	// when
	got, err := archfit.LoadExceptions(strings.NewReader(src), "m")

	// then
	require.NoError(t, err)
	assert.Empty(t, got)
}

func Test_LoadExceptions_shouldReturnErrInvalidExceptions_whenYAMLIsMalformed(t *testing.T) {
	t.Parallel()

	// given
	src := "m: [unclosed"

	// when
	_, err := archfit.LoadExceptions(strings.NewReader(src), "m")

	// then
	require.ErrorIs(t, err, archfit.ErrInvalidExceptions)
}

func finding(rule, subject string) archfit.Finding {
	return archfit.Finding{Rule: rule, Subject: subject, Message: subject + ": msg"}
}

func exception(rule, target string) archfit.Exception {
	return archfit.Exception{Rule: rule, Target: target, Reason: "legacy"}
}

func Test_Filter_shouldDropFinding_whenTargetEqualsSubject(t *testing.T) {
	t.Parallel()

	// given
	fs := []archfit.Finding{finding(archfit.RuleRepoMethods, subjRepo)}
	ex := []archfit.Exception{exception(archfit.RuleRepoMethods, subjRepo)}

	// when
	kept, _ := archfit.Filter(fs, ex)

	// then
	assert.Empty(t, kept)
}

func Test_Filter_shouldNotReturnUnused_whenExceptionMatches(t *testing.T) {
	t.Parallel()

	// given
	fs := []archfit.Finding{finding(archfit.RuleRepoMethods, subjRepo)}
	ex := []archfit.Exception{exception(archfit.RuleRepoMethods, subjRepo)}

	// when
	_, unused := archfit.Filter(fs, ex)

	// then
	assert.Empty(t, unused)
}

func Test_Filter_shouldDropFinding_whenTargetIsTypeOfSubject(t *testing.T) {
	t.Parallel()

	// given
	fs := []archfit.Finding{finding(archfit.RuleRepoMethods, subjRepo)}
	ex := []archfit.Exception{exception(archfit.RuleRepoMethods, pkgGateway+".QuestionRepository")}

	// when
	kept, _ := archfit.Filter(fs, ex)

	// then
	assert.Empty(t, kept)
}

func Test_Filter_shouldKeepFinding_whenTargetIsOnlyNamePrefix(t *testing.T) {
	t.Parallel()

	// given
	fs := []archfit.Finding{finding(archfit.RuleRepoMethods, subjRepo)}
	ex := []archfit.Exception{exception(archfit.RuleRepoMethods, subjQuest)}

	// when
	kept, _ := archfit.Filter(fs, ex)

	// then
	assert.Equal(t, fs, kept)
}

func Test_Filter_shouldKeepFinding_whenRuleDiffers(t *testing.T) {
	t.Parallel()

	// given
	fs := []archfit.Finding{finding(archfit.RuleRepoMethods, subjRepo)}
	ex := []archfit.Exception{exception(archfit.RuleLimitErr, subjRepo)}

	// when
	kept, _ := archfit.Filter(fs, ex)

	// then
	assert.Equal(t, fs, kept)
}

func Test_Filter_shouldReturnUnused_whenExceptionMatchesNothing(t *testing.T) {
	t.Parallel()

	// given
	fs := []archfit.Finding{finding(archfit.RuleRepoMethods, subjRepo)}
	ex := []archfit.Exception{exception(archfit.RuleLimitErr, subjRepo)}

	// when
	_, unused := archfit.Filter(fs, ex)

	// then
	assert.Equal(t, ex, unused)
}
