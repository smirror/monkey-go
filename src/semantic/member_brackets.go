package semantic

import "monkey-go/src/ast"

func (r *resolver) memberBracket(index *ast.IndexExpression, ctx context) bool {
	field, ok := index.Left.(*ast.FieldExpression)
	if !ok || len(index.TypeArguments) == 0 {
		return false
	}
	r.expression(field, ctx)
	r.captureMethodCandidates(field.Name.Literal, ctx)
	for _, arg := range index.TypeArguments {
		r.typeSyntax(arg, ctx)
	}
	r.result.MemberBrackets[index] = true
	return true
}
