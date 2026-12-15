package verify

import (
	"math"
	"monkey-go/src/ast"
	"monkey-go/src/literalfit"
	"monkey-go/src/object"
	"monkey-go/src/sequence"
	"monkey-go/src/types"
	"strconv"
)

// Keys are fresh SMT definitions. On a Result, the entry also certifies
// that every safe execution produces Ok, independently of any fallback.
func (e *encoder) shaped(out term, shape []int) term {
	e.knownShapes[out.value] = shape
	return out
}

func (e *encoder) sameShape(out, src term) term {
	if shape, known := e.knownShapes[src.value]; known {
		return e.shaped(out, shape)
	}
	return out
}

func literalIndices(items []ast.Expression) ([]int64, bool) {
	values := make([]int64, len(items))
	for i, expr := range items {
		x, ok := literalfit.IntegerValue(expr)
		if !ok || !x.IsInt64() {
			return nil, false
		}
		values[i] = x.Int64()
	}
	return values, true
}

func literalVector(expr ast.Expression) ([]int64, bool) {
	array, ok := expr.(*ast.ArrayLiteral)
	if !ok {
		return nil, false
	}
	return literalIndices(array.Elements)
}

func dimensions(values []int64) ([]int, bool) {
	shape := make([]int, len(values))
	for i, n := range values {
		if n < 0 || n > math.MaxInt {
			return nil, false
		}
		shape[i] = int(n)
	}
	return shape, true
}

func (e *encoder) literalShape(out term, expr ast.Expression, source *term) term {
	axes, literal := literalVector(expr)
	if !literal {
		return out
	}
	shape, ok := dimensions(axes)
	if !ok {
		return out
	}
	count, valid := object.DenseElementCount(shape)
	if !valid || count > sequence.MaxDenseElements {
		return out
	}
	if source != nil && !e.sameSize(*source, count) {
		return out
	}
	return e.shaped(out, shape)
}

func (e *encoder) sameSize(source term, count int) bool {
	shape, known := e.knownShapes[source.value]
	size, _ := object.DenseElementCount(shape)
	return known && size == count
}

func sequenceUnits(sort string, units []string) string {
	switch len(units) {
	case 0:
		return app("as seq.empty", sort)
	case 1:
		return units[0]
	default:
		return app("seq.++", units...)
	}
}

type tensorInput struct {
	shape   []int
	data    string
	element *types.Type
}

func (e *encoder) tensorInput(n ast.Node, src term) (tensorInput, error) {
	switch src.typ.Kind() {
	case types.Array, types.Matrix, types.Tensor:
	default:
		return tensorInput{}, unsupported(n, "operation requires a dense sequence")
	}
	shape, ok := e.knownShapes[src.value]
	if !ok {
		return tensorInput{}, unsupported(n, "operation requires a statically known shape")
	}
	m := e.sequenceLayout(src)
	return tensorInput{shape, m.data, src.typ.Arguments()[0]}, nil
}

func (input tensorInput) at(i int) term {
	return term{app("seq.nth", input.data, strconv.Itoa(i)), "true", input.element}
}
