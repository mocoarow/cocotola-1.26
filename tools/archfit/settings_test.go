package archfit_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/mocoarow/cocotola-1.26/tools/archfit"
)

func Test_DefaultSettings_shouldEnableEveryRule(t *testing.T) {
	t.Parallel()

	// given
	want := archfit.Settings{
		RepoMethods:   archfit.Rule{Enabled: true},
		DomainOp:      archfit.Rule{Enabled: true},
		VersionedSave: archfit.Rule{Enabled: true},
		OccRetry:      archfit.Rule{Enabled: true},
		LimitErr:      archfit.Rule{Enabled: true},
	}

	// when
	got := archfit.DefaultSettings()

	// then
	assert.Equal(t, want, got)
}
