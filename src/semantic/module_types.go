package semantic

import "monkey-go/src/ast"

// Type qualifiers use the ordinary lexical namespace binding visible at
// the annotation site, but create no runtime reads or closure captures.
// Type syntax is literal: macro identifier parameters do not substitute it.
func (r *resolver) typeSyntax(typ *ast.TypeExpression, ctx context) {
	r.typeSyntaxForward(typ, ctx, nil)
}

func (r *resolver) typeSyntaxForward(typ *ast.TypeExpression, ctx context, pending *[]*ast.TypeExpression) {
	if typ == nil {
		return
	}
	if typ.Qualifier.Literal != "" {
		name := &ast.Identifier{Token: typ.Qualifier, Value: typ.Qualifier.Literal}
		ast.SetSpan(name, typ.Qualifier.Span)
		_, visible := ctx.scope.resolve(name.Symbol())
		if pending != nil && !visible && r.state.builtins[name.Value] == 0 {
			*pending = append(*pending, typ)
		} else if id := r.lookup(name, ctx); id != 0 {
			if b := r.result.Bindings[id]; b.Mutable || b.ByName || b.Kind == BuiltinBinding {
				r.errorAt(typ.Qualifier.Span, "type qualifier must be an immutable eager module binding")
			} else {
				r.result.TypeQualifiers[typ] = id
			}
		}
	}
	for _, arg := range typ.Arguments {
		r.typeSyntaxForward(arg, ctx, pending)
	}
	for _, param := range typ.Parameters {
		r.typeSyntaxForward(param.Type, ctx, pending)
	}
	for _, param := range typ.TypeParameters {
		r.typeSyntaxForward(param, ctx, pending)
	}
	r.typeSyntaxForward(typ.Constraint, ctx, pending)
	r.typeSyntaxForward(typ.Result, ctx, pending)
}

func (r *resolver) patternTypeSyntax(pattern *ast.Pattern, ctx context) {
	if pattern == nil {
		return
	}
	r.typeSyntax(pattern.EnumType, ctx)
	r.typeSyntax(pattern.StructType, ctx)
	r.patternTypeSyntax(pattern.Payload, ctx)
	for _, element := range pattern.Elements {
		r.patternTypeSyntax(element, ctx)
	}
}

// The engine marks only a module's final synthetic export tuple. A bare
// identifier may export a declared type, but a type is not a value. Reject
// a name that is visible in both namespaces instead of silently choosing.
func (r *resolver) moduleExports(node *ast.TupleLiteral, ctx context) {
	for _, expr := range node.Elements {
		if name, ok := expr.(*ast.Identifier); ok {
			if _, declared := r.state.typeShapes[name.Value]; declared {
				_, value := ctx.scope.resolve(name.Symbol())
				if value || r.state.builtins[name.Value] != 0 {
					r.errorAt(name.Span(), "ambiguous module export %s: both a type and a value", name.Value)
					continue
				}
				r.result.TypeExports[name] = true
				continue
			}
		}
		r.expression(expr, ctx)
	}
}
