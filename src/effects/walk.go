package effects

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/token"
	"monkey-go/src/types"
)

// The initializer evaluates value declarations but not function bodies.
// Visit each body on its own, including closures in arguments and defer blocks.
func (u *unit) scan() {
	for _, s := range u.Program.Statements {
		d, ok := s.(*ast.LetStatement)
		if !ok || u.decls[d] == nil {
			u.walk(u.init, s)
			continue
		}
		if _, literal := d.Value.(*ast.FunctionLiteral); !literal {
			v := u.decls[d]
			u.init.call(v, d.Name.Value, d.Span())
			u.walk(v, d.Value)
		}
	}
	for _, fn := range u.bodies {
		u.walk(fn.vertex, fn.literal.Body)
	}
}

func (u *unit) walk(v *vertex, expr ast.Node) {
	// Rewrite calls the visitor on original nodes, before copying. The
	// reference and operation maps are keyed by exactly these pointers.
	ast.Rewrite(expr, func(n ast.Node) (ast.Node, bool) {
		switch x := n.(type) {
		case *ast.FunctionLiteral, *ast.TypeExpression, *ast.Contract:
			return n, false
		case *ast.CallExpression:
			u.call(v, x)
			return n, false
		case *ast.Identifier:
			u.access(v, x)
		case *ast.InfixExpression:
			if skipsRight(x) {
				return n, false
			}
			u.arithmetic(v, x, x.Operator)
		case *ast.PrefixExpression:
			u.arithmetic(v, x, x.Operator)
		}
		return n, true
	})
}

// Mirror the checker's literal-only short circuit. A nonliteral guard
// may allow the right hand side to run, so both sides must be considered.
func skipsRight(expr *ast.InfixExpression) bool {
	b, ok := expr.Left.(*ast.Boolean)
	return ok && token.IsLogical(expr.Operator) && b.Value != (expr.Operator == token.AND)
}

func (u *unit) access(v *vertex, name *ast.Identifier) {
	ref, ok := u.References[name]
	if !ok || ref.Access == semantic.LocalAccess {
		return
	}
	if ref.Use != semantic.Write && u.Bindings[ref.Binding].Mutable {
		u.mark(v, StateRead, name.Value, name.Span())
	}
	if ref.Use != semantic.Read {
		u.mark(v, StateWrite, name.Value, name.Span())
	}
}

// Overflow is a failure too. This is a may-analysis, not constant folding.
func (u *unit) arithmetic(v *vertex, node ast.Node, op string) {
	if binary := token.CompoundOperator(op); binary != "" {
		op = binary
	}
	switch op {
	case "+", "-", "*", "/", "%", "<<", ">>":
		if u.Types[node].Kind() != types.String {
			u.mark(v, ArithmeticFailure, op, node.Span())
		}
	}
}
