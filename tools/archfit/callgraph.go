package archfit

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

type call struct {
	fn   *types.Func
	expr *ast.CallExpr
}

// callGraph finds the calls made by the functions declared in one package.
type callGraph struct {
	pass  *analysis.Pass
	decls map[*types.Func]*ast.FuncDecl
}

func newCallGraph(pass *analysis.Pass) *callGraph {
	decls := map[*types.Func]*ast.FuncDecl{}

	for _, file := range pass.Files {
		for _, decl := range file.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || fd.Body == nil {
				continue
			}

			if fn, ok := pass.TypesInfo.Defs[fd.Name].(*types.Func); ok {
				decls[fn.Origin()] = fd
			}
		}
	}

	return &callGraph{pass: pass, decls: decls}
}

// callees returns the calls in the body of fn, including those in function literals.
func (g *callGraph) callees(fn *types.Func) []call {
	fd, ok := g.decls[fn.Origin()]
	if !ok {
		return nil
	}

	var calls []call

	ast.Inspect(fd.Body, func(n ast.Node) bool {
		expr, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}

		if callee := g.calleeOf(expr); callee != nil {
			calls = append(calls, call{fn: callee, expr: expr})
		}

		return true
	})

	return calls
}

// calleeOf returns the called function; a method of an instantiated type keeps its type arguments.
func (g *callGraph) calleeOf(expr *ast.CallExpr) *types.Func {
	if sel, ok := expr.Fun.(*ast.SelectorExpr); ok {
		if selection, ok := g.pass.TypesInfo.Selections[sel]; ok {
			if fn, ok := selection.Obj().(*types.Func); ok {
				return fn
			}
		}
	}

	fn, _ := typeutil.Callee(g.pass.TypesInfo, expr).(*types.Func)

	return fn
}
