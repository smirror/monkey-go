package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"slices"
)

func (l interpreterLowering) localCaptures(fn *ast.FunctionLiteral) []ast.Symbol {
	a := l.result.Analysis
	frame := a.Frames[a.Functions[fn]]
	if frame == nil {
		return nil
	}
	var ids []semantic.BindingID
	for id := range frame.Captures {
		if a.Scopes[a.Bindings[id].Scope].Kind != semantic.RootScope {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	names := make([]ast.Symbol, len(ids))
	for i, id := range ids {
		names[i] = a.Bindings[id].Symbol
	}
	return names
}
