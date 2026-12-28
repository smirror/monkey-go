package verify

import (
	"math/big"
	"monkey-go/src/ast"
	"monkey-go/src/token"
	"monkey-go/src/types"
)

func numeral(n *big.Int) string {
	if n.Sign() < 0 {
		return "(- " + new(big.Int).Abs(n).String() + ")"
	}
	return n.String()
}

// Mathematical integers are constrained to the source type's exact width.
// Every intermediate checked arithmetic result receives its own range check.
func inRange(value string, typ *types.Type) string {
	bits := typ.NumericWidth()
	min := new(big.Int)
	if typ.Signed() {
		bits--
		min.Neg(new(big.Int).Lsh(big.NewInt(1), uint(bits)))
	}
	max := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), uint(bits)), big.NewInt(1))
	return app("and", app("<=", numeral(min), value), app("<=", value, numeral(max)))
}

func (e *encoder) binary(n *ast.InfixExpression, typ *types.Type, env bindings) (term, error) {
	if token.IsAssignment(n.Operator) {
		return e.assignment(n, typ, env)
	}
	a, err := e.expression(n.Left, env)
	if err != nil {
		return term{}, err
	}
	if token.IsLogical(n.Operator) {
		return e.controlLogical(n, typ, a, env)
	}
	b, err := e.expression(n.Right, env)
	if err != nil {
		return term{}, err
	}
	return e.strictBinary(n, typ, a, b)
}

// Compound assignments reuse the checked operation on the captured old value.
func (e *encoder) strictBinary(n *ast.InfixExpression, t *types.Type, a, b term) (term, error) {
	if t.Kind() == types.Never {
		return term{"true", "false", t}, nil
	}
	if definedScalar(a.typ) || definedScalar(b.typ) {
		return e.nominalBinary(n, t, a, b)
	}
	if n.Operator == "+" && types.Equal(types.ScalarBase(t), types.Text) {
		return e.result(t, app("seq.++", a.value, b.value), all(a.safe, b.safe)), nil
	}
	if !scalar(a.typ) || !scalar(b.typ) {
		return e.aggregateComparison(n, t, a, b)
	}
	return e.numericBinary(n, t, a, b)
}

func (e *encoder) nominalBinary(n *ast.InfixExpression, t *types.Type, a, b term) (term, error) {
	if types.Equal(a.typ, b.typ) {
		return e.definedBinary(n, t, a, b)
	}
	return e.aggregateComparison(n, t, a, b)
}

func (e *encoder) aggregateComparison(n *ast.InfixExpression, t *types.Type, a, b term) (term, error) {
	if n.Operator != "==" && n.Operator != "!=" {
		return term{}, unsupported(n, "unsupported aggregate comparison")
	}
	if !types.Equal(t, types.Bool) {
		return term{}, unsupported(n, "comparison result")
	}
	value, err := e.compareAggregate(n, a, b)
	if err != nil {
		return term{}, err
	}
	if n.Operator == "!=" {
		value = app("not", value)
	}
	return e.result(t, value, all(a.safe, b.safe)), nil
}

func (e *encoder) numericBinary(n *ast.InfixExpression, t *types.Type, a, b term) (term, error) {
	if a.typ.Kind() == types.Float || b.typ.Kind() == types.Float {
		return e.floatBinary(n, t, a, b)
	}
	switch n.Operator {
	case "==", "!=", "<", "<=", ">", ">=":
		return e.compare(n, t, a, b)
	case "+", "-", "*", "/", "%", "&", "|", "^", "<<", ">>":
		if !matchingIntegers(t, a, b) {
			return term{}, unsupported(n, "integer arithmetic requires matching widths")
		}
		return e.arithmetic(n.Operator, t, a, b), nil
	default:
		return term{}, unsupported(n, "operator "+n.Operator)
	}
}

func matchingIntegers(t *types.Type, a, b term) bool {
	if t.Kind() != types.Integer {
		return false
	}
	return types.Equal(t, a.typ) && types.Equal(t, b.typ)
}

func (e *encoder) compare(n *ast.InfixExpression, typ *types.Type, a, b term) (term, error) {
	if !types.Equal(typ, types.Bool) {
		return term{}, unsupported(n, "comparison result")
	}
	op := n.Operator
	if op == "==" {
		op = "="
	}
	if op == "!=" {
		op = "distinct"
	}
	ints := a.typ.Kind() == types.Integer && b.typ.Kind() == types.Integer
	if !ints && !boolComparison(op, a.typ, b.typ) {
		return term{}, unsupported(n, "comparison operands")
	}
	return e.result(typ, app(op, a.value, b.value), app("and", a.safe, b.safe)), nil
}

func boolComparison(op string, a, b *types.Type) bool {
	if op != "=" && op != "distinct" {
		return false
	}
	return types.Equal(a, types.Bool) && types.Equal(b, types.Bool)
}

func (e *encoder) arithmetic(op string, typ *types.Type, a, b term) term {
	if token.IsBitwise(op) {
		return e.bitwise(op, typ, a, b)
	}
	safe := app("and", a.safe, b.safe)
	var value string
	switch op {
	case "/", "%":
		// SMT integer div rounds differently for negative operands. Use
		// unsigned magnitudes and explicitly restore the quotient's sign.
		// For remainder, min/-1 is legal: the quotient is only a math term.
		q := e.quotient(a.value, b.value)
		safe = app("and", safe, app("distinct", b.value, "0"))
		if op == "%" {
			value = app("-", a.value, app("*", q, b.value))
		} else {
			value = q
		}
	default:
		value = app(op, a.value, b.value)
	}
	value = e.define("Int", value)
	return e.result(typ, value, app("and", safe, inRange(value, typ)))
}

func (e *encoder) quotient(a, b string) string {
	negativeA, negativeB := app("<", a, "0"), app("<", b, "0")
	absA := app("ite", negativeA, app("-", a), a)
	absB := app("ite", negativeB, app("-", b), b)
	magnitude := e.define("Int", app("div", absA, absB))
	return e.define("Int", app("ite", app("xor", negativeA, negativeB), app("-", magnitude), magnitude))
}
