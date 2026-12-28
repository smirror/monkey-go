package verify

import (
	"monkey-go/src/ast"
	"monkey-go/src/object"
	"monkey-go/src/sequence"
	"monkey-go/src/types"
	"slices"
)

func (e *encoder) tensorNumeric(n *ast.CallExpression, receiver, arg term, t *types.Type) (term, error) {
	op := e.callField(n).Name.Literal
	switch op {
	case "add", "sub", "mul", "div":
		left, knownLeft := e.knownShapes[receiver.value]
		right, knownRight := e.knownShapes[arg.value]
		if t.Kind() == types.Result && knownLeft != knownRight {
			if knownLeft {
				return e.symbolicZip(t, receiver, arg, op, left)
			}
			return e.symbolicZip(t, receiver, arg, op, right)
		}
	}
	left, err := e.tensorInput(n, receiver)
	if err != nil {
		return term{}, err
	}
	safe := all(receiver.safe, arg.safe)
	switch op {
	case "sum", "min", "max":
		return e.tensorReduce(n, left, op, safe)
	}
	right, err := e.tensorInput(n, arg)
	if err != nil {
		return term{}, err
	}
	pair := tensorPair{left, right, safe}
	if op == "matmul" {
		return e.tensorProduct(t, pair)
	}
	return e.tensorZip(t, pair, op)
}

type tensorPair struct {
	left, right tensorInput
	safe        string
}

func (e *encoder) tensorScalar(op string, x, y term) (term, error) {
	if x.typ.Kind() == types.Float {
		return e.floatBinary(&ast.InfixExpression{Operator: op}, x.typ, x, y)
	}
	return e.arithmetic(op, x.typ, x, y), nil
}

func (e *encoder) tensorZip(t *types.Type, p tensorPair, op string) (term, error) {
	if !slices.Equal(p.left.shape, p.right.shape) {
		return e.tensorError(t, p.safe, sequence.UnequalShapes)
	}
	size, _ := object.DenseElementCount(p.left.shape)
	if size > sequence.MaxDenseElements {
		return e.tensorError(t, p.safe, sequence.ElementwiseLimit)
	}
	if err := e.reserveTensor(size); err != nil {
		return term{}, err
	}
	operator := map[string]string{"add": "+", "sub": "-", "mul": "*", "div": "/"}[op]
	values := make([]term, size)
	for i := range values {
		v, err := e.tensorScalar(operator, p.left.at(i), p.right.at(i))
		if err != nil {
			return term{}, err
		}
		values[i] = v
	}
	return e.tensorOutput(t, p.left.shape, values, p.safe), nil
}

func (e *encoder) tensorProduct(t *types.Type, p tensorPair) (term, error) {
	plan, ok := sequence.PlanMatmul(p.left.shape, p.right.shape)
	if !ok {
		return e.tensorError(t, p.safe, sequence.InvalidMatmul)
	}
	size, ok := object.DenseElementCount(plan.Shape)
	if !ok || size > sequence.MaxDenseElements {
		return e.tensorError(t, p.safe, sequence.MatmulLimit)
	}
	if err := e.reserveTensor(size); err != nil {
		return term{}, err
	}
	values := make([]term, size)
	for i := range values {
		v, err := e.tensorDot(plan, p, i)
		if err != nil {
			return term{}, err
		}
		values[i] = v
	}
	return e.tensorOutput(t, plan.Shape, values, p.safe), nil
}

func (e *encoder) tensorDot(plan sequence.Matmul, p tensorPair, i int) (term, error) {
	if err := e.reserveTensor(plan.Inner); err != nil {
		return term{}, err
	}
	x, y := plan.Bases(i)
	sum := term{cutoffValue(p.left.element), "true", p.left.element}
	for k := 0; k < plan.Inner; k++ {
		product, err := e.tensorScalar("*", p.left.at(x+k), p.right.at(y+k*plan.Columns))
		if err != nil {
			return term{}, err
		}
		sum, err = e.tensorScalar("+", sum, product)
		if err != nil {
			return term{}, err
		}
	}
	return sum, nil
}
