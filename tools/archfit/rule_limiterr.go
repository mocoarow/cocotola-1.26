package archfit

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
)

const (
	errPrefix         = "Err"
	limitFragment     = "Limit"
	duplicateFragment = "Duplicate"
	exceedFragment    = "Exceed"
)

func checkLimitErr(pass *analysis.Pass) {
	if layerOf(pass.Pkg.Path()) != layerUsecase {
		return
	}

	for _, file := range pass.Files {
		for _, decl := range file.Decls {
			if fd, ok := decl.(*ast.FuncDecl); ok && fd.Body != nil {
				checkLimitErrReturns(pass, fd)
			}
		}
	}
}

func checkLimitErrReturns(pass *analysis.Pass, fd *ast.FuncDecl) {
	owner := pass.TypesInfo.Defs[fd.Name]
	if owner == nil {
		return
	}

	ast.Inspect(fd.Body, func(n ast.Node) bool {
		ret, ok := n.(*ast.ReturnStmt)
		if !ok {
			return true
		}

		for _, result := range ret.Results {
			reportLimitIdents(pass, owner, result)
		}

		return true
	})
}

func reportLimitIdents(pass *analysis.Pass, owner types.Object, expr ast.Expr) {
	ast.Inspect(expr, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if ok && isLimitSentinel(pass.TypesInfo.Uses[id]) {
			report(pass, RuleLimitErr, id.Pos(), subject(owner),
				"a usecase must not return a limit or duplicate error; let the aggregate decide")
		}

		return true
	})
}

func isLimitSentinel(obj types.Object) bool {
	v, ok := obj.(*types.Var)
	if !ok || v.Pkg() == nil || v.Parent() != v.Pkg().Scope() {
		return false
	}

	return layerOf(v.Pkg().Path()) == layerDomain &&
		strings.HasPrefix(v.Name(), errPrefix) &&
		hasLimitFragment(v.Name())
}

func hasLimitFragment(name string) bool {
	return strings.Contains(name, limitFragment) ||
		strings.Contains(name, duplicateFragment) ||
		strings.Contains(name, exceedFragment)
}
