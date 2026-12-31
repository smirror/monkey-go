package evaluator

import (
	"monkey-go/src/object"
	"monkey-go/src/sequence"
	"monkey-go/src/types"
	"slices"
)

func evalDenseBinary(op string, left denseOperand, rightValue object.Object, checked *types.Type) object.Object {
	right, ok := denseValue(rightValue)
	if !ok {
		return newError("dense operands require matching collection kinds")
	}
	element := denseNumericElement(checked, left.tensor, right.tensor)
	if !types.RuntimeNumeric(element) {
		return newError("dense arithmetic requires primitive numeric elements")
	}
	if op == "dense_matmul" {
		return denseMatmul(left, right, element)
	}
	return denseZip(op, left.tensor, right.tensor, element)
}
func denseZip(op string, left, right *object.Tensor, element *types.Type) object.Object {
	shape := left.Shape()
	if !slices.Equal(shape, right.Shape()) {
		return denseFailure(sequence.UnequalShapes)
	}
	if left.Len() > maxTensorZeroElements {
		return denseFailure(sequence.ElementwiseLimit)
	}
	values := make([]object.Object, left.Len())
	operator := denseOperator(op)
	for i := range values {
		x, _ := left.FlatAt(i)
		y, _ := right.FlatAt(i)
		out := checkedDenseScalar(operator, x, y, element)
		if isEvaluationExit(out) {
			return out
		}
		values[i] = out
	}
	out := denseOutput(shape, values)
	if isEvaluationExit(out) {
		return out
	}
	return denseResult(out.(*object.Tensor), false)
}
func denseOperator(op string) string {
	switch op {
	case "dense_add":
		return "+"
	case "dense_sub":
		return "-"
	case "dense_mul":
		return "*"
	default:
		return "/"
	}
}
func checkedDenseScalar(op string, a, b object.Object, element *types.Type) object.Object {
	if !validDenseNumber(a, element) || !validDenseNumber(b, element) {
		return newError("dense operands require the same primitive numeric type")
	}
	return evalInfixExpression(op, a, b)
}
