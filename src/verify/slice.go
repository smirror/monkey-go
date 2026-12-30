package verify

import (
	"fmt"
	"monkey-go/src/ast"
	"monkey-go/src/sequence"
	"monkey-go/src/types"
	"strconv"
)

func (e *encoder) slice(n *ast.SliceExpression, t *types.Type, env bindings) (term, error) {
	r, err := e.expression(n.Left, env)
	if err != nil {
		return term{}, err
	}
	if !types.Equal(r.typ, t) {
		return e.exitingSlice(n, r, env, t)
	}
	if n.Indexed() {
		return e.indexedSlice(n, r, env)
	}
	return e.presentSlice(n, r, env)
}

// A Never endpoint prevents normal completion on a hit. A conditional
// lookup can still miss and return None without evaluating the endpoints.
func (e *encoder) exitingSlice(n *ast.SliceExpression, r term, env bindings, t *types.Type) (term, error) {
	if !e.exitingBound(n) {
		return term{}, unsupported(n, "slice receiver type")
	}
	if r.typ.Kind() == types.Union {
		if n.Indexed() && t.Kind() == types.None {
			return e.indexedSlice(n, r, env)
		}
	} else if t.Kind() == types.Never && r.typ.Kind() != types.None {
		_, err := e.presentSlice(n, r, env)
		return term{"true", "false", t}, err
	}
	return term{}, unsupported(n, "unexpected slice exit type")
}

func (e *encoder) exitingBound(n *ast.SliceExpression) bool {
	for _, bound := range n.Bounds() {
		if bound != nil && e.nodeType(bound).Kind() == types.Never {
			return true
		}
	}
	return false
}

func (e *encoder) indexedSlice(n *ast.SliceExpression, r term, env bindings) (term, error) {
	if r.typ.Kind() == types.None {
		// A literal tuple miss is statically absent. Diagnose unsupported
		// expressions as usual, but do not require the dead endpoints to be safe.
		_, err := e.sliceBounds(n, env, "false")
		return r, err
	}
	if r.typ.Kind() != types.Union {
		return e.presentSlice(n, r, env)
	}
	return e.conditionalSlice(n, r, env)
}

func (e *encoder) conditionalSlice(n *ast.SliceExpression, r term, env bindings) (term, error) {
	cases := e.unionCases(r.typ, r.value)
	if len(cases) != 2 {
		return term{}, unsupported(n, "indexed slice requires one payload type")
	}
	hit, miss := cases[0], cases[1]
	if hit.typ.Kind() == types.None {
		hit, miss = miss, hit
	}
	if miss.typ.Kind() != types.None {
		return term{}, unsupported(n, "indexed slice requires a missing alternative")
	}
	part, err := e.sliceOnHit(n, term{hit.value, "true", hit.typ}, env, hit.guard)
	if err != nil {
		return term{}, err
	}
	if e.nodeType(n).Kind() == types.None {
		// The continuation records faults and exits before fallthrough.
		return term{miss.value, all(r.safe, miss.guard), miss.typ}, nil
	}
	value, err := e.widen(n, part, r.typ)
	if err != nil {
		return term{}, err
	}
	return e.guardedLookup(r.safe, hit.guard, value, term{r.value, "true", r.typ}), nil
}

// Only a hit evaluates an endpoint. A miss rejoins the continuation
// unchanged, whereas a failed ? on a hit must skip every later endpoint.
func (e *encoder) guardedSliceEndpoint(expr ast.Expression, env bindings, take string) (term, error) {
	flow := e.propagation
	if flow == nil || take == "true" {
		return e.expression(expr, env)
	}
	before := flow.active
	flow.active = e.define("Bool", all(before, take))
	v, err := e.expression(expr, env)
	miss := all(before, app("not", take))
	flow.active = e.define("Bool", app("or", miss, flow.active))
	return v, err
}

func (e *encoder) sliceBounds(n *ast.SliceExpression, env bindings, take string) ([]term, error) {
	bounds := n.Bounds()
	values := make([]term, len(bounds))
	for i, expr := range bounds {
		if expr == nil {
			continue
		}
		v, err := e.guardedSliceEndpoint(expr, env, take)
		if err != nil {
			return nil, err
		}
		if v.typ.Kind() == types.Never {
			// No live path consumes this endpoint.
			v = term{"0", v.safe, types.I64}
		}
		if !types.Equal(v.typ, types.I64) {
			return nil, unsupported(expr, "slice endpoint must be i64")
		}
		values[i] = v
	}
	return values, nil
}

func (e *encoder) presentSlice(n *ast.SliceExpression, r term, env bindings) (term, error) {
	return e.sliceOnHit(n, r, env, "true")
}

func (e *encoder) sliceOnHit(n *ast.SliceExpression, r term, env bindings, take string) (term, error) {
	bounds, err := e.sliceBounds(n, env, take)
	if err != nil {
		return term{}, err
	}
	if n.Columns != nil {
		if r.typ.Kind() != types.Matrix {
			return term{}, unsupported(n, "two-axis slice requires Matrix")
		}
		return e.matrixSlice(n, r, bounds), nil
	}
	data := r.value
	switch r.typ.Kind() {
	case types.String:
		data = e.textUnits(data)
	case types.Array:
	default:
		return term{}, unsupported(n, "slice requires Array or String")
	}
	window := e.sliceAxis(app("seq.len", data), bounds)
	value := app("seq.extract", data, window.start, window.size)
	if r.typ.Kind() == types.String {
		// Unlike indexing, materializing []rune re-encodes invalid units as U+FFFD.
		value = app("joinRunes", value)
	}
	out := e.result(r.typ, value, all(r.safe, window.safe))
	return e.sliceShape(n, r, out), nil
}

type sliceWindow struct{ start, size, safe string }

// Normalize signed endpoints in mathematical integers before clipping.
func (e *encoder) sliceAxis(length string, bounds []term) sliceWindow {
	length = e.define("Int", length)
	ends := [2]string{"0", length}
	safe := "true"
	for i, b := range bounds {
		if b.typ == nil {
			continue
		}
		safe = all(safe, b.safe)
		p, _ := position(length, b.value)
		ends[i] = e.define("Int", app("ite", app("<", p, "0"), "0", app("ite", app(">", p, length), length, p)))
	}
	size := app("ite", app("<", ends[0], ends[1]), app("-", ends[1], ends[0]), "0")
	return sliceWindow{ends[0], e.define("Int", size), safe}
}

func (e *encoder) matrixSlice(n *ast.SliceExpression, r term, bounds []term) term {
	l := e.layouts[r.typ.ID()]
	stride := l.field(0, 1, r.value)
	rows := e.sliceAxis(l.field(0, 0, r.value), bounds[:2])
	cols := e.sliceAxis(stride, bounds[2:])
	data := e.matrixRows(e.sequenceLayout(r), stride, rows, cols)
	value := l.construct(0, []string{rows.size, cols.size, data})
	out := e.result(r.typ, value, all(r.safe, rows.safe, cols.safe))
	return e.sliceShape(n, r, out)
}

// The first k rows of a window are the first k-1 rows followed by the
// selected interval of row k-1. Never divide by a possibly zero width.
func (e *encoder) matrixRows(m sequenceMetadata, stride string, rows, cols sliceWindow) string {
	e.next++
	name := "window" + strconv.Itoa(e.next)
	sort := e.sort(m.dataType)
	prev := app("-", "k", "1")
	start := app("+", app("*", app("+", rows.start, prev), stride), cols.start)
	row := app("seq.extract", m.data, start, cols.size)
	empty := app("or", app("<=", "k", "0"), app("=", cols.size, "0"))
	body := app("ite", empty, app("as seq.empty", sort), app("seq.++", app(name, prev), row))
	fmt.Fprintf(&e.out, "(define-fun-rec %s ((k Int)) %s %s)\n", name, sort, body)
	return app(name, rows.size)
}

// Literal slices of known shapes can feed shape-dependent operations.
func (e *encoder) sliceShape(n *ast.SliceExpression, r, out term) term {
	shape, ok := e.knownShapes[r.value]
	if !ok {
		return out
	}
	bounds := n.Bounds()
	result := make([]int, len(shape))
	for axis, length := range shape {
		size, known := literalExtent(length, bounds[axis*2:axis*2+2])
		if !known {
			return out
		}
		result[axis] = size
	}
	return e.shaped(out, result)
}

func literalExtent(length int, bounds []ast.Expression) (int, bool) {
	limits := [2]int64{0, int64(length)}
	for j, expr := range bounds {
		if expr == nil {
			continue
		}
		v, literal := tupleLiteralPosition(expr)
		if !literal {
			return 0, false
		}
		limits[j] = v
	}
	lo, hi := sequence.SliceBounds(length, limits[0], limits[1])
	return hi - lo, true
}
