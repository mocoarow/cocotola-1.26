package archfit

import (
	"go/types"

	"golang.org/x/tools/go/analysis"
)

const (
	gormSavePath      = libPath + "/gateway/gormsave"
	firestoreSavePath = libPath + "/gateway/firestoresave"
	saveVersionedName = "SaveVersioned"
)

func checkVersionedSave(pass *analysis.Pass) {
	entity := entityOf(pass.Pkg)
	if entity == nil {
		return
	}

	graph := newCallGraph(pass)

	for _, repo := range repositories(pass) {
		named, ok := types.Unalias(repo.Type()).(*types.Named)
		if !ok {
			continue
		}

		for method := range named.Methods() {
			if method.Name() == saveMethod {
				checkSave(pass, graph, entity, method)
			}
		}
	}
}

func checkSave(pass *analysis.Pass, graph *callGraph, entity *types.Interface, method *types.Func) {
	if !takesAggregate(method, entity) {
		report(pass, RuleVersionedSave, method.Pos(), subject(method),
			"Save must take an aggregate that has a version (versioned.Entity)")

		return
	}

	if !reachesSaveVersioned(graph, method, map[*types.Func]bool{}) {
		report(pass, RuleVersionedSave, method.Pos(), subject(method),
			"Save must store the aggregate with gormsave.SaveVersioned or firestoresave.SaveVersioned")
	}
}

func takesAggregate(method *types.Func, entity *types.Interface) bool {
	params := method.Signature().Params()
	for param := range params.Variables() {
		if isAggregate(param.Type(), entity) {
			return true
		}
	}

	return false
}

func reachesSaveVersioned(graph *callGraph, fn *types.Func, seen map[*types.Func]bool) bool {
	fn = fn.Origin()
	if seen[fn] {
		return false
	}

	seen[fn] = true

	for _, c := range graph.callees(fn) {
		if isSaveVersioned(c.fn) || reachesSaveVersioned(graph, c.fn, seen) {
			return true
		}
	}

	return false
}

func isSaveVersioned(fn *types.Func) bool {
	if fn.Pkg() == nil || fn.Name() != saveVersionedName {
		return false
	}

	path := fn.Pkg().Path()

	return path == gormSavePath || path == firestoreSavePath
}
