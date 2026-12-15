package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
)

func (l interpreterLowering) associatedIdentifier(field *ast.FieldExpression, id semantic.BindingID) *ast.Identifier {
	symbol := l.result.Analysis.Bindings[id].Symbol
	tok := field.Name
	tok.Literal = symbol.Name
	out := &ast.Identifier{Token: tok, Value: symbol.Name, Context: symbol.Context}
	ast.SetSpan(out, field.Span())
	return out
}

func (l interpreterLowering) associatedCall(n *ast.CallExpression, field *ast.FieldExpression) *ast.CallExpression {
	if field == nil {
		return nil
	}
	out := *n
	if id := l.result.associatedValues[field]; id != 0 {
		out.Function = l.associatedIdentifier(field, id)
	} else if owner := l.result.importedAssociated[field]; owner != "" {
		callee := *field
		callee.AssociatedOwner = owner
		out.Function = &callee
	} else {
		return nil
	}
	out.CheckedSignature = l.result.callSignatures[n]
	if layout := l.result.AssociatedLayout(field); layout != nil {
		specialized := &ast.SpecializedExpression{Value: out.Function, Signature: out.CheckedSignature, Owner: layout}
		ast.SetSpan(specialized, field.Span())
		out.Function = specialized
	}
	out.Arguments = make([]ast.Expression, len(n.Arguments))
	for i, arg := range n.Arguments {
		out.Arguments[i] = ast.Rewrite(arg, l.node).(ast.Expression)
	}
	return &out
}
