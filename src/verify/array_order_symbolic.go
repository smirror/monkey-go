package verify

import (
	"fmt"
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

// Only the checked default domains reach this path. Real keys compare
// represented finite numbers exactly; even off a safe path, fp.to_real
// still denotes some real, so the ordering cannot become inconsistent.
func (o *arrayOrdering) defaultLess(a, b string) string {
	t := o.input.typ.Arguments()[0]
	switch t.Kind() {
	case types.String:
		return o.arrayBytesLess(a, b)
	case types.Integer:
		return app("<", a, b)
	case types.Never:
		return "false"
	default:
		return app("<", o.orderKey(t, a), o.orderKey(t, b))
	}
}

func (o *arrayOrdering) orderKey(t *types.Type, x string) string {
	key := "0.0"
	for _, c := range o.unionCases(t, x) {
		key = app("ite", c.guard, exactNumericReal(term{c.value, "true", c.typ}), key)
	}
	return key
}

// Compare one unsigned byte at a time. Equal heads recur on shorter
// sequences; an empty sequence precedes exactly the nonempty sequences.
func (o *arrayOrdering) arrayBytesLess(a, b string) string {
	if o.bytesLess == "" {
		o.next++
		o.bytesLess = fmt.Sprintf("bytesLess%d", o.next)
		fmt.Fprintf(&o.out, `(define-fun-rec %[1]s ((a %[2]s) (b %[2]s)) Bool
 (let ((n (seq.len a)) (m (seq.len b)) (x (seq.nth a 0)) (y (seq.nth b 0)))
  (ite (= n 0) (> m 0) (and (> m 0)
   (ite (= x y) (%[1]s (seq.extract a 1 (- n 1)) (seq.extract b 1 (- m 1))) (bvult x y))))))
`, o.bytesLess, textSort)
	}
	return app(o.bytesLess, a, b)
}

type arrayLess func(string, string) string

// The constraints must admit an output for EVERY input. Never instantiate
// them with an arbitrary callback, even if the caller promises an order.
func (o *arrayOrdering) symbolicOrder() (term, error) {
	if o.cmp.node == nil {
		return o.orderPermutation(o.defaultLess)
	}
	body := o.cmp.node.Body.Statements
	if len(body) == 1 {
		if stmt, ok := body[0].(*ast.ExpressionStatement); ok {
			return o.directOrder(stmt.Expression)
		}
		if stmt, ok := body[0].(*ast.ReturnStatement); ok {
			return o.directOrder(stmt.ReturnValue)
		}
	}
	return term{}, unsupported(o.site, "symbolic array sort requires a single total comparison")
}

func (o *arrayOrdering) directOrder(expr ast.Expression) (term, error) {
	if v, ok := expr.(*ast.Boolean); ok && !v.Value {
		return o.input, nil
	}
	ascending, known := o.numericOrder(expr)
	if !known {
		return term{}, unsupported(expr, "symbolic array sort requires a direct numeric < or > on the two parameters, or false")
	}
	if ascending {
		return o.orderPermutation(o.defaultLess)
	}
	return o.orderPermutation(func(a, b string) string { return o.defaultLess(b, a) })
}

// Match resolved parameters, not their spelling. Reversing the operands
// and reversing the operator each flip the direction once.
func (o *arrayOrdering) numericOrder(expr ast.Expression) (ascending, known bool) {
	cmp, ok := expr.(*ast.InfixExpression)
	if !ok || !types.RuntimeNumeric(o.input.typ.Arguments()[0]) {
		return false, false
	}
	if cmp.Operator != "<" && cmp.Operator != ">" {
		return false, false
	}
	left, right := o.orderParam(cmp.Left), o.orderParam(cmp.Right)
	if left < 0 || right < 0 {
		return false, false
	}
	return (left == 0) == (cmp.Operator == "<"), left != right
}

func (o *arrayOrdering) orderParam(expr ast.Expression) int {
	id, ok := expr.(*ast.Identifier)
	if !ok || !types.Equal(o.nodeType(id), o.input.typ.Arguments()[0]) {
		return -1
	}
	for i, param := range o.cmp.node.Parameters {
		if o.analysis.References[id].Binding == o.analysis.Declarations[param] {
			return i
		}
	}
	return -1
}

// Each output slot copies a source slot by SMT identity. The (key, source
// index) pairs increase strictly, so no source slot occurs twice. Equal
// finite lengths then give a bijection, including every duplicate and tie.
func (o *arrayOrdering) orderPermutation(less arrayLess) (term, error) {
	o.next++
	out := fmt.Sprintf("sorted%d", o.next)
	index := fmt.Sprintf("origin%d", o.next)
	length := app("seq.len", o.input.value)
	fmt.Fprintf(&o.out, "(declare-const %s %s)\n(declare-fun %s (Int) Int)\n", out, o.sort(o.input.typ), index)
	items, err := o.quantifiedIndex(out, func(i string) (string, error) {
		p := app(index, i)
		copyItem := app("=", app("seq.nth", out, i), app("seq.nth", o.input.value, p))
		return all(app("<=", "0", p), app("<", p, length), copyItem), nil
	})
	if err != nil {
		return term{}, err
	}
	bounds := all(app("<=", "0", "i"), app("<", "i", "j"), app("<", "j", length))
	a, b := app("seq.nth", out, "i"), app("seq.nth", out, "j")
	stable := all(app("not", less(b, a)), app("<", app(index, "i"), app(index, "j")))
	ordered := "(forall ((i Int) (j Int)) " + app("=>", bounds, app("or", less(a, b), stable)) + ")"
	// Expose the trivial case without quantifiers for small countermodels.
	permutation := app("ite", app("<=", length, "1"), app("=", out, o.input.value), all(items, ordered))
	fmt.Fprintf(&o.out, "(assert %s)\n(assert %s)\n", app("=", app("seq.len", out), length), permutation)
	return term{out, o.input.safe, o.input.typ}, nil
}
