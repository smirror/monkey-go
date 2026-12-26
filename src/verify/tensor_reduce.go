package verify

import (
	"monkey-go/src/ast"
	"monkey-go/src/object"
	"monkey-go/src/sequence"
	"monkey-go/src/types"
)

func (e *encoder) tensorReduce(n *ast.CallExpression, src tensorInput, op, safe string) (term, error) {
	axis, literal := literalIndices(n.Arguments)
	if !literal {
		return term{}, unsupported(n, "reduction requires a literal axis")
	}
	indices, err := e.indexTensor(src)
	if err != nil {
		return term{}, err
	}
	t := e.nodeType(n)
	lanes, ok := indices.Reduction(axis[0], sequence.MaxDenseElements)
	if !ok {
		return term{e.placeholder(t), "false", t}, nil
	}
	if op != "sum" && emptyLanes(lanes) {
		return e.tensorError(t, safe, sequence.EmptyAxis)
	}
	values, err := e.tensorLanes(src, lanes, op)
	if err != nil {
		return term{}, err
	}
	return e.tensorOutput(t, lanes.Shape(), values, safe), nil
}

func (e *encoder) tensorLanes(src tensorInput, lanes *object.AxisReduction, op string) ([]term, error) {
	if err := e.reserveTensor(lanes.Len()); err != nil {
		return nil, err
	}
	values := make([]term, lanes.Len())
	for i := range values {
		v, err := e.tensorLane(src, lanes, i, op)
		if err != nil {
			return nil, err
		}
		values[i] = v
	}
	return values, nil
}

func emptyLanes(lanes *object.AxisReduction) bool { return lanes.Width() == 0 && lanes.Len() != 0 }

func (e *encoder) tensorLane(src tensorInput, lanes *object.AxisReduction, i int, op string) (term, error) {
	acc := term{cutoffValue(src.element), "true", src.element}
	for j := 0; j < lanes.Width(); j++ {
		index, _ := lanes.At(i, j)
		next := src.at(int(index.(*object.Integer).Value))
		switch {
		case op == "sum":
			value, err := e.tensorScalar("+", acc, next)
			if err != nil {
				return term{}, err
			}
			acc = value
		case j == 0:
			acc = next
		default:
			acc = e.extremum(op, acc, next)
		}
	}
	return acc, nil
}

func (e *encoder) extremum(op string, acc, next term) term {
	compare := "<"
	if acc.typ.Kind() == types.Float {
		compare = "fp.lt"
	}
	a, b := next.value, acc.value
	if op == "max" {
		a, b = b, a
	}
	return e.result(acc.typ, app("ite", app(compare, a, b), next.value, acc.value), "true")
}
