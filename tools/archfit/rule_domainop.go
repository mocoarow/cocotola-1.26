package archfit

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

const setterPrefix = "Set"

func checkDomainOp(pass *analysis.Pass) {
	if layerOf(pass.Pkg.Path()) != layerGateway {
		return
	}

	for _, file := range pass.Files {
		for _, decl := range file.Decls {
			if fd, ok := decl.(*ast.FuncDecl); ok && fd.Body != nil {
				checkDomainOpCalls(pass, fd)
			}
		}
	}
}

func checkDomainOpCalls(pass *analysis.Pass, fd *ast.FuncDecl) {
	owner := pass.TypesInfo.Defs[fd.Name]
	if owner == nil {
		return
	}

	ast.Inspect(fd.Body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}

		if fn, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Func); ok && isDomainMutator(fn) {
			report(pass, RuleDomainOp, call.Pos(), subject(owner),
				"a gateway must not change an aggregate; let the usecase call the aggregate and save it")
		}

		return true
	})
}

func isDomainMutator(fn *types.Func) bool {
	sig := fn.Signature()
	recv := sig.Recv()

	if recv == nil || fn.Pkg() == nil || layerOf(fn.Pkg().Path()) != layerDomain {
		return false
	}

	if _, ok := recv.Type().(*types.Pointer); !ok {
		return false
	}

	return sig.Params().Len() > 0 && !strings.HasPrefix(fn.Name(), setterPrefix) && !returnsOnlyBool(sig)
}

func returnsOnlyBool(sig *types.Signature) bool {
	if sig.Results().Len() != 1 {
		return false
	}

	basic, ok := sig.Results().At(0).Type().Underlying().(*types.Basic)

	return ok && basic.Kind() == types.Bool
}
