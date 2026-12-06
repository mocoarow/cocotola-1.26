package archfit

import (
	"go/types"
	"regexp"

	"golang.org/x/tools/go/analysis"
)

var repoMethodPattern = regexp.MustCompile(`^(Find[A-Za-z0-9]*|Save|Delete)$`)

func checkRepoMethods(pass *analysis.Pass) {
	for _, tn := range repositories(pass) {
		named, ok := tn.Type().(*types.Named)
		if !ok {
			continue
		}

		for method := range named.Methods() {
			if method.Exported() && !repoMethodPattern.MatchString(method.Name()) {
				report(pass, RuleRepoMethods, method.Pos(), subject(method),
					"a repository only finds, saves and deletes aggregates; move the operation into the aggregate and call Save")
			}
		}
	}
}
