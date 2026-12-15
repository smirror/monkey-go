package evaluator

import (
	"monkey-go/src/ast"
	"monkey-go/src/object"
	"monkey-go/src/sequence"
	"unicode/utf8"
)

func evalSliceExpression(node *ast.SliceExpression, env *object.Environment) object.Object {
	receiver := eval(node.Left, env)
	if isEvaluationExit(receiver) {
		return receiver
	}
	length, ok := sliceLength(receiver)
	if !ok {
		return newError("cannot slice %T; expected Array or String", receiver)
	}
	start, failure := evalSliceBound(node.Start, 0, env)
	if failure != nil {
		return failure
	}
	stop, failure := evalSliceBound(node.Stop, int64(length), env)
	if failure != nil {
		return failure
	}
	return ApplySlice(receiver,start,stop)
}

// ApplySlice clips already evaluated endpoints in elements or Unicode code points.
func ApplySlice(receiver object.Object, start, stop int64) object.Object {
	switch value := receiver.(type) {
	case *object.Array:
		return value.Slice(start, stop)
	case *object.String:
		points := []rune(value.Value)
		lo, hi := sequence.SliceBounds(len(points), start, stop)
		return &object.String{Value: string(points[lo:hi])}
	default:
		return newError("invalid slice receiver")
	}
}

func sliceLength(value object.Object) (int, bool) {
	switch receiver := value.(type) {
	case *object.Array:
		return receiver.Len(), true
	case *object.String:
		return utf8.RuneCountInString(receiver.Value), true
	default:
		return 0, false
	}
}

func evalSliceBound(expr ast.Expression, fallback int64, env *object.Environment) (int64, object.Object) {
	if expr == nil {
		return fallback, nil
	}
	value := eval(expr, env)
	if isEvaluationExit(value) {
		return 0, value
	}
	n, ok := value.(*object.Integer)
	if !ok {
		return 0, withErrorSpan(newError("slice endpoint must be i64"), expr.Span())
	}
	return n.Value, nil
}
