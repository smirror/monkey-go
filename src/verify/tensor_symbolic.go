package verify

import (
	"monkey-go/src/ast"
	"monkey-go/src/sequence"
	"monkey-go/src/types"
)

func (e *encoder) elementwise(n *ast.CallExpression, a, b term, op string) (term, error) {
	t := e.nodeType(n)
	if t.Kind() != types.Result {
		return term{}, unsupported(n, "elementwise arithmetic requires a Result")
	}
	left, knownLeft := e.knownShapes[a.value]
	right, knownRight := e.knownShapes[b.value]
	if !knownLeft && !knownRight {
		return term{}, unsupported(n, "elementwise arithmetic requires one statically known shape")
	}
	x, y := e.sequenceLayout(a), e.sequenceLayout(b)
	pair := tensorPair{
		left:  tensorInput{left, x.data, a.typ.Arguments()[0]},
		right: tensorInput{right, y.data, b.typ.Arguments()[0]},
		safe:  all(a.safe, b.safe),
	}
	if knownLeft && knownRight {
		return e.tensorZip(t, pair, op)
	}
	// Either operand fixes the entire expansion on the equal-shape path.
	if knownLeft {
		pair.right.shape = left
	} else {
		pair.left.shape = right
	}
	return e.symbolicZip(t, pair, op, app("=", x.shape, y.shape))
}

func (e *encoder) symbolicZip(t *types.Type, pair tensorPair, op, equal string) (term, error) {
	match, err := e.tensorZip(t, pair, op)
	if err != nil {
		return term{}, err
	}
	miss, err := e.tensorError(t, pair.safe, sequence.UnequalShapes)
	if err != nil {
		return term{}, err
	}
	return e.shapeChoice(equal, match, miss), nil
}

// A mismatch returns Err before any scalar operation, but all operands
// have already been evaluated. Do not mark the merged Result as shaped:
// unwrapOr may select a fallback of a different shape.
func (e *encoder) shapeChoice(ok string, match, miss term) term {
	return e.result(match.typ, app("ite", ok, match.value, miss.value), app("ite", ok, match.safe, miss.safe))
}

// Axis zero selects a contiguous interval of logical row-major data.
// Derive the stride from the validated data length; when the leading
// dimension is zero every slice is empty, regardless of the other axes.
func (e *encoder) symbolicSlice(n *ast.CallExpression, receiver term, args []term, t *types.Type) (term, error) {
	if !types.Equal(t, receiver.typ) {
		return term{}, unsupported(n, "sliceAxis requires a dense result")
	}
	axis, literal := literalIndices(n.Arguments[:1])
	if !literal || axis[0] != 0 {
		return term{}, unsupported(n, "sliceAxis requires a statically known shape or literal axis zero")
	}
	m := e.sequenceLayout(receiver)
	dim := e.define("Int", app("seq.nth", m.shape, "0"))
	lo, hi := e.sliceEndpoint(dim, args[1]), e.sliceEndpoint(dim, args[2])
	count := e.define("Int", app("ite", app("<", lo, hi), app("-", hi, lo), "0"))
	stride := e.define("Int", app("ite", app("=", dim, "0"), "0", app("div", app("seq.len", m.data), dim)))
	data := app("seq.extract", m.data, app("*", lo, stride), app("*", count, stride))
	tail := app("seq.extract", m.shape, "1", app("-", m.rank, "1"))
	shape := app("seq.++", app("seq.unit", count), tail)
	safe := all(receiver.safe, app(">", m.rank, "0"))
	return e.result(t, e.packSequence(t, shape, data), safe), nil
}

func (e *encoder) sliceEndpoint(dim string, bound term) string {
	p, _ := position(dim, bound.value)
	return e.define("Int", app("ite", app("<", p, "0"), "0", app("ite", app(">", p, dim), dim, p)))
}
