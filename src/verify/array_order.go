package verify

import (
	"monkey-go/src/ast"
	"strconv"
)

// A known length lets us model the actual calls, not just the ordering
// promised by a well-behaved predicate. Elements may still be symbolic.
type arrayOrdering struct {
	*encoder
	site      *ast.CallExpression
	input     term
	cmp       function
	safety    []string
	bytesLess string
}

func (e *encoder) arrayOrder(n *ast.CallExpression, receiver ast.Expression, env bindings) (term, error) {
	r, err := e.expression(receiver, env)
	if err != nil {
		return term{}, err
	}
	order := arrayOrdering{encoder: e, site: n, input: r, safety: []string{r.safe}}
	if len(n.Arguments) != 0 {
		order.cmp, err = e.arrayComparator(n.Arguments[0])
		if err != nil {
			return term{}, err
		}
	}
	shape := e.knownShapes[r.value]
	if len(shape) != 1 {
		return order.symbolicOrder()
	}
	if shape[0] < 2 {
		return r, nil
	}
	run, err := order.sortRun(0, shape[0])
	if err != nil {
		return term{}, err
	}
	return e.shaped(e.result(r.typ, run.data, all(order.safety...)), shape), nil
}

func (e *encoder) arrayComparator(expr ast.Expression) (function, error) {
	var fn function
	switch arg := expr.(type) {
	case *ast.FunctionLiteral:
		fn = function{e.proofUnit, arg, e.nodeType(arg)}
	case *ast.Identifier:
		fn = e.functions[e.analysis.References[arg].Binding]
	}
	if fn.node == nil {
		return function{}, unsupported(expr, "array sort requires a function literal or immutable top-level comparator")
	}
	if err := e.signature(fn); err != nil {
		return function{}, unsupported(expr, "array sort comparator: "+err.Error())
	}
	return fn, nil
}

type arrayOrderRun struct {
	data string
	size int
}

func (o *arrayOrdering) sortRun(start, size int) (arrayOrderRun, error) {
	if size == 1 {
		x := app("seq.nth", o.input.value, strconv.Itoa(start))
		return arrayOrderRun{app("seq.unit", x), 1}, nil
	}
	mid := size / 2
	left, err := o.sortRun(start, mid)
	if err != nil {
		return arrayOrderRun{}, err
	}
	right, err := o.sortRun(start+mid, size-mid)
	if err != nil {
		return arrayOrderRun{}, err
	}
	return o.mergeOrderRuns(left, right)
}

func (run arrayOrderRun) head(index string) (string, string) {
	n := strconv.Itoa(run.size)
	// Even on exhausted paths, keep selectors in range. The copy and
	// comparator guards below ensure no such placeholder is observed.
	return app("seq.nth", run.data, app("mod", index, n)), app("<", index, n)
}

// Match builtin.mergeRuns: ask whether right precedes left, taking left
// on ties. After k outputs, the cursors sum to k. Only one needs storing.
func (o *arrayOrdering) mergeOrderRuns(left, right arrayOrderRun) (arrayOrderRun, error) {
	size := left.size + right.size
	units := make([]string, size)
	i := "0"
	for k := range units {
		a, hasLeft := left.head(i)
		b, hasRight := right.head(app("-", strconv.Itoa(k), i))
		takeRight := app("not", hasLeft)
		if k < size-1 {
			less, err := o.compareHeads(b, a, all(hasLeft, hasRight))
			if err != nil {
				return arrayOrderRun{}, err
			}
			takeRight = o.define("Bool", app("or", takeRight, all(hasRight, less)))
			i = o.define("Int", app("ite", takeRight, i, app("+", i, "1")))
		}
		units[k] = app("seq.unit", app("ite", takeRight, b, a))
	}
	data := o.define(o.sort(o.input.typ), app("seq.++", units...))
	return arrayOrderRun{data, size}, nil
}

func (o *arrayOrdering) compareHeads(a, b, active string) (string, error) {
	if err := o.charge(); err != nil {
		return "", unsupported(o.site, "array sort expansion limit exceeded")
	}
	if o.cmp.node == nil {
		return o.defaultLess(a, b), nil
	}
	t := o.input.typ.Arguments()[0]
	less, err := o.apply(o.cmp, []term{{a, "true", t}, {b, "true", t}})
	if err != nil {
		return "", err
	}
	o.safety = append(o.safety, app("=>", active, less.safe))
	return less.value, nil
}
