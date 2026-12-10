package archfit

import (
	"cmp"
	"go/token"
	"go/types"
	"maps"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
)

const (
	occPath    = libPath + "/usecase/occ"
	retryName  = "Retry"
	findPrefix = "Find"
)

type visit struct {
	fn      *types.Func
	inRetry bool
}

// occWalk collects what the functions reachable from one entry point read and save.
type occWalk struct {
	graph *callGraph
	seen  map[visit]bool
	read  map[types.Type]bool
	saved map[types.Type]bool
}

func checkOccRetry(pass *analysis.Pass) {
	if layerOf(pass.Pkg.Path()) != layerUsecase {
		return
	}

	graph := newCallGraph(pass)

	for _, fn := range sortedByPos(graph) {
		if !fn.Exported() {
			continue
		}

		w := &occWalk{
			graph: graph,
			seen:  map[visit]bool{},
			read:  map[types.Type]bool{},
			saved: map[types.Type]bool{},
		}
		w.walk(fn, false)

		if w.savesWhatItRead() {
			report(pass, RuleOccRetry, fn.Pos(), subject(fn),
				"find and save the aggregate inside occ.Retry so a conflict is retried")
		}
	}
}

func sortedByPos(graph *callGraph) []*types.Func {
	return slices.SortedFunc(maps.Keys(graph.decls), func(a, b *types.Func) int {
		return cmp.Compare(a.Pos(), b.Pos())
	})
}

func (w *occWalk) savesWhatItRead() bool {
	for t := range w.saved {
		if w.read[t] {
			return true
		}
	}

	return false
}

func (w *occWalk) walk(fn *types.Func, inRetry bool) {
	v := visit{fn: fn.Origin(), inRetry: inRetry}
	if w.seen[v] {
		return
	}

	w.seen[v] = true

	calls := w.graph.callees(fn)
	retryArgs := retryArguments(calls)

	for _, c := range calls {
		inside := inRetry || within(retryArgs, c.expr.Pos())
		w.record(c, inside)
		w.walk(c.fn, inside)
	}
}

func (w *occWalk) record(c call, inRetry bool) {
	if strings.HasPrefix(c.fn.Name(), findPrefix) {
		if t := firstResultType(c.fn); t != nil {
			w.read[t] = true
		}
	}

	if inRetry || c.fn.Name() != saveMethod {
		return
	}

	if t := aggregateParamType(c.fn); t != nil {
		w.saved[t] = true
	}
}

type span struct{ from, to token.Pos }

func retryArguments(calls []call) []span {
	var spans []span

	for _, c := range calls {
		if isRetry(c.fn) && len(c.expr.Args) > 0 {
			spans = append(spans, span{from: c.expr.Args[0].Pos(), to: c.expr.Rparen})
		}
	}

	return spans
}

func within(spans []span, pos token.Pos) bool {
	for _, s := range spans {
		if s.from <= pos && pos < s.to {
			return true
		}
	}

	return false
}

func isRetry(fn *types.Func) bool {
	return fn.Pkg() != nil && fn.Pkg().Path() == occPath && fn.Name() == retryName
}

func firstResultType(fn *types.Func) types.Type {
	results := fn.Signature().Results()
	if results.Len() == 0 {
		return nil
	}

	t := deref(results.At(0).Type())
	if s, ok := t.Underlying().(*types.Slice); ok {
		t = deref(s.Elem())
	}

	return types.Unalias(t)
}

func aggregateParamType(fn *types.Func) types.Type {
	for param := range fn.Signature().Params().Variables() {
		t := types.Unalias(deref(param.Type()))
		if _, isTypeParam := t.(*types.TypeParam); isTypeParam || isAggregate(param.Type()) {
			return t
		}
	}

	return nil
}
