package archfit

import (
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
)

// subjectSep separates the subject from the description in a diagnostic message.
const subjectSep = ": "

// subject names obj as <package path>.<type>[.<method>] or <package path>.<name>.
func subject(obj types.Object) string {
	if fn, ok := obj.(*types.Func); ok {
		if recv := fn.Signature().Recv(); recv != nil {
			if named, ok := types.Unalias(deref(recv.Type())).(*types.Named); ok {
				return obj.Pkg().Path() + "." + named.Obj().Name() + "." + fn.Name()
			}
		}
	}

	return obj.Pkg().Path() + "." + obj.Name()
}

func deref(t types.Type) types.Type {
	if p, ok := t.(*types.Pointer); ok {
		return p.Elem()
	}

	return t
}

func report(pass *analysis.Pass, rule string, pos token.Pos, subj, msg string) {
	pass.Report(analysis.Diagnostic{
		Pos:            pos,
		End:            token.NoPos,
		Category:       rule,
		Message:        subj + subjectSep + msg,
		URL:            "",
		SuggestedFixes: nil,
		Related:        nil,
	})
}
