package semantic

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
	"strings"
)

// A single dot is used for both type qualification and value members.
// Only a bare, lexically visible type name may qualify a type member.
// No fallback is attempted if the same spelling denotes a visible value.
func (r *resolver) member(field *ast.FieldExpression, ctx context) bool {
	if r.qualifiedMember(field, ctx, false) {
		return true
	}
	r.expression(field.Left, ctx)
	return false
}

func (r *resolver) qualifiedMember(field *ast.FieldExpression, ctx context, write bool) bool {
	name, args := ast.MemberTypeQualifier(field)
	if name == nil {
		return false
	}
	_, declared := r.state.typeShapes[name.Value]
	if !declared && !types.IsSourceTypeName(name.Value) {
		return false
	}
	_, value := ctx.scope.resolve(name.Symbol())
	if value || r.state.builtins[name.Value] != 0 {
		r.errorAt(name.Span(), "ambiguous member qualifier %s: both a type and a value; rename the value or type", name.Value)
		return true
	}
	if write {
		r.errorAt(field.Span(), "cannot assign to type member %s.%s", name.Value, field.Name.Literal)
		return true
	}
	for _, arg := range args {
		r.typeSyntax(arg, ctx)
	}
	for _, id := range ctx.scope.root().names {
		b := r.result.Bindings[id]
		if strings.HasPrefix(b.Symbol.Name, "$associated$") && strings.HasSuffix(b.Symbol.Name, "."+field.Name.Literal) {
			r.access(b, ctx.scope.info.Frame)
		}
	}
	r.result.TypeMembers[field] = true
	return true
}
