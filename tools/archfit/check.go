package archfit

import (
	"errors"
	"fmt"
	"go/token"
	"sort"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/checker"
	"golang.org/x/tools/go/packages"
)

var (
	// ErrLoad is returned when a package could not be loaded or type-checked.
	ErrLoad = errors.New("load packages")
	// ErrAnalyze is returned when the analyzer failed on a package.
	ErrAnalyze = errors.New("analyze packages")
)

// Check runs a on pkgs and returns its diagnostics sorted by position.
func Check(pkgs []*packages.Package, a *analysis.Analyzer) ([]Finding, error) {
	if len(pkgs) == 0 {
		return nil, fmt.Errorf("%w: no packages matched", ErrLoad)
	}

	if msgs := loadErrors(pkgs); len(msgs) > 0 {
		return nil, fmt.Errorf("%w: %s", ErrLoad, strings.Join(msgs, "; "))
	}

	graph, err := checker.Analyze([]*analysis.Analyzer{a}, pkgs, nil)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrAnalyze, err)
	}

	var findings []Finding

	for _, act := range graph.Roots {
		if act.Err != nil {
			return nil, fmt.Errorf("%w: %s: %w", ErrAnalyze, act.Package.PkgPath, act.Err)
		}

		for _, d := range act.Diagnostics {
			findings = append(findings, toFinding(act.Package.Fset, d))
		}
	}

	sortFindings(findings)

	return findings, nil
}

func loadErrors(pkgs []*packages.Package) []string {
	var msgs []string

	packages.Visit(pkgs, nil, func(p *packages.Package) {
		for _, e := range p.Errors {
			msgs = append(msgs, e.Error())
		}
	})

	return msgs
}

func toFinding(fset *token.FileSet, d analysis.Diagnostic) Finding {
	subj, _, _ := strings.Cut(d.Message, subjectSep)

	return Finding{
		Rule:    d.Category,
		Subject: subj,
		Message: d.Message,
		Pos:     fset.Position(d.Pos),
	}
}

func sortFindings(fs []Finding) {
	sort.SliceStable(fs, func(i, j int) bool {
		a, b := fs[i].Pos, fs[j].Pos
		if a.Filename != b.Filename {
			return a.Filename < b.Filename
		}

		if a.Line != b.Line {
			return a.Line < b.Line
		}

		return a.Column < b.Column
	})
}
