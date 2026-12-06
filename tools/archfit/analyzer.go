package archfit

import (
	"flag"
	"reflect"

	"golang.org/x/tools/go/analysis"
)

// Name is the name of the analyzer.
const Name = "archfit"

const doc = "report code that breaks the DDD rules of CLAUDE.md"

// NewAnalyzer returns an analyzer that checks with s. Its flags override s.
func NewAnalyzer(s Settings) *analysis.Analyzer {
	r := &runner{settings: s}
	a := &analysis.Analyzer{
		Name:             Name,
		Doc:              doc,
		URL:              "",
		Flags:            flag.FlagSet{Usage: nil},
		Run:              r.run,
		RunDespiteErrors: false,
		Requires:         nil,
		ResultType:       reflect.TypeFor[struct{}](),
		FactTypes:        nil,
	}
	registerFlags(&a.Flags, &r.settings)

	return a
}

type runner struct {
	settings Settings
}

func (r *runner) run(pass *analysis.Pass) (any, error) {
	if isLib(pass.Pkg.Path()) {
		return struct{}{}, nil
	}

	if r.settings.RepoMethods.Enabled {
		checkRepoMethods(pass)
	}

	if r.settings.DomainOp.Enabled {
		checkDomainOp(pass)
	}

	if r.settings.VersionedSave.Enabled {
		checkVersionedSave(pass)
	}

	if r.settings.OccRetry.Enabled {
		checkOccRetry(pass)
	}

	if r.settings.LimitErr.Enabled {
		checkLimitErr(pass)
	}

	return struct{}{}, nil
}
