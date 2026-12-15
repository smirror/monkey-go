package evaluator

import (
	"monkey-go/src/fixedint"
	"monkey-go/src/object"
	"monkey-go/src/types"
)

func complement(operand object.Object) object.Object {
	v, ok := object.FixedIntegerNumber(operand)
	if !ok {
		return newError("operator ~ is not defined for %s", operand.Type())
	}
	typ := object.NumberDescriptor(operand)
	return integerResult(typ, v.Not(typ.NumericWidth(), typ.Signed()))
}

func bitwise(op string, left, right object.Object) object.Object {
	typ := object.NumberDescriptor(left)
	a, ok := object.FixedIntegerNumber(left)
	if !ok || !types.Equal(typ, object.NumberDescriptor(right)) {
		return newError("operator %s is not defined for %s and %s", op, left.Type(), right.Type())
	}
	b, _ := object.FixedIntegerNumber(right)
	switch op {
	case "&":
		return integerResult(typ, a.And(b, typ.Signed()))
	case "|":
		return integerResult(typ, a.Or(b, typ.Signed()))
	case "^":
		return integerResult(typ, a.Xor(b, typ.Signed()))
	default:
		return shift(op, typ, a, b)
	}
}

func shift(op string, typ *types.Type, a, b fixedint.Value) object.Object {
	n, ok := b.Int64()
	if !ok || uint64(n) >= uint64(typ.NumericWidth()) {
		return newError("shift count out of range for %s", typ)
	}
	if op == ">>" {
		return integerResult(typ, a.Rsh(uint(n)))
	}
	v, ok := a.Lsh(uint(n))
	if !ok {
		return newError("integer overflow for %s", typ)
	}
	return integerResult(typ, v)
}

func integerResult(typ *types.Type, v fixedint.Value) object.Object {
	if !types.Equal(typ, types.I64) {
		return checkedFixedInteger(typ, v)
	}
	n, ok := v.Int64()
	if !ok {
		return newError("integer overflow for i64")
	}
	return &object.Integer{Value: n}
}
