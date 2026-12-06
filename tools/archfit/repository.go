package archfit

import (
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
)

const (
	repositorySuffix = "Repository"
	saveMethod       = "Save"
)

// repositories returns the types of a gateway package that are named *Repository or have a Save method.
func repositories(pass *analysis.Pass) []*types.TypeName {
	if layerOf(pass.Pkg.Path()) != layerGateway {
		return nil
	}

	var repos []*types.TypeName

	scope := pass.Pkg.Scope()
	for _, name := range scope.Names() {
		tn, ok := scope.Lookup(name).(*types.TypeName)
		if !ok || tn.IsAlias() || types.IsInterface(tn.Type()) {
			continue
		}

		if strings.HasSuffix(tn.Name(), repositorySuffix) || hasSave(tn) {
			repos = append(repos, tn)
		}
	}

	return repos
}

func hasSave(tn *types.TypeName) bool {
	methods := types.NewMethodSet(types.NewPointer(tn.Type()))
	for method := range methods.Methods() {
		if method.Obj().Name() == saveMethod {
			return true
		}
	}

	return false
}
