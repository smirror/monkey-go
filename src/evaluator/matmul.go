package evaluator

import (
	"monkey-go/src/object"
	"monkey-go/src/sequence"
	"monkey-go/src/types"
)

type matmulPlan struct {
	sequence.Matmul
	left, right *object.Tensor
}

func denseMatmul(left, right denseOperand, element *types.Type) object.Object {
	layout, ok := sequence.PlanMatmul(left.tensor.Shape(), right.tensor.Shape())
	if !ok {
		return denseFailure("matmul requires matching batch shapes and inner dimensions")
	}
	size, ok := object.DenseElementCount(layout.Shape)
	if !ok || size > maxTensorZeroElements {
		return denseFailure("matmul output size or overflow")
	}
	p := matmulPlan{layout, left.tensor, right.tensor}
	values := make([]object.Object, size)
	for i := range values {
		v := p.dot(i, element)
		if isEvaluationExit(v) {
			return v
		}
		values[i] = v
	}
	out := denseOutput(layout.Shape, values)
	if isEvaluationExit(out) {
		return out
	}
	return denseResult(out.(*object.Tensor), left.fixed && right.fixed)
}

func (p matmulPlan) dot(i int, element *types.Type) object.Object {
	x, y := p.Bases(i)
	if types.Equal(element, types.I64) {
		return p.dotI64(x, y)
	}
	acc := numericZero(element)
	for k := 0; k < p.Inner; k++ {
		a, _ := p.left.FlatAt(x + k)
		b, _ := p.right.FlatAt(y + k*p.Columns)
		product := checkedDenseScalar("*", a, b, element)
		if isEvaluationExit(product) {
			return product
		}
		acc = evalInfixExpression("+", acc, product)
		if isEvaluationExit(acc) {
			return acc
		}
	}
	return acc
}

// Keep the accumulator unboxed and preserve the two scalar error sites.
func (p matmulPlan) dotI64(x, y int) object.Object {
	var sum int64
	for k := 0; k < p.Inner; k++ {
		a, _ := p.left.FlatAt(x + k)
		b, _ := p.right.FlatAt(y + k*p.Columns)
		l, lok := a.(*object.Integer)
		r, rok := b.(*object.Integer)
		if !lok || !rok {
			return newError("dense operands require the same primitive numeric type")
		}
		product, ok := checkedMultiply(l.Value, r.Value)
		if !ok {
			return integerOverflow("*", l.Value, r.Value)
		}
		next, ok := checkedAdd(sum, product)
		if !ok {
			return integerOverflow("+", sum, product)
		}
		sum = next
	}
	return &object.Integer{Value: sum}
}
