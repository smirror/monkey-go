package builtin

import (
	"iter"
	"math"
	"monkey-go/src/object"
	"monkey-go/src/types"
	"slices"
	"unicode/utf8"
)

// StandardFunction is private to the named embedded module. Only pure,
// capability-free functions can use the VM's existing builtin operands.
type StandardFunction struct {
	Module, Name string
	Signature    *types.Type
	Value        *object.Builtin
}

func StandardFunctions() iter.Seq[StandardFunction] {
	return slices.Values(standardFunctions)
}

func primitive(module, name string, fn object.BuiltinFunction, result *types.Type, inputs ...*types.Type) StandardFunction {
	params := make([]types.Parameter, len(inputs))
	for i, t := range inputs {
		params[i].Type = t
	}
	typ, err := types.Callable(params, result)
	if err != nil {
		panic(err)
	}
	value := &object.Builtin{Fn: func(args ...object.Object) object.Object {
		if len(args) != len(inputs) {
			return runtimeError("wrong number of arguments to %s", name)
		}
		return fn(args...)
	}}
	return StandardFunction{module, name, typ, value}
}

func resultOf(t *types.Type) *types.Type {
	return dataType(types.Result, t, types.Text)
}

func dataType(kind types.Kind, params ...*types.Type) *types.Type {
	result, err := types.Apply(kind, params...)
	if err != nil {
		panic(err)
	}
	return result
}

func dataError(code string) object.Object {
	return Err(&object.String{Value: code})
}

const maxDataBytes = 1 << 20
const maxDataItems = 1 << 16

func inputText(arg object.Object) (string, object.Object) {
	s, ok := arg.(*object.String)
	if !ok {
		return "", runtimeError("expected String")
	}
	if len(s.Value) > maxDataBytes {
		return "", dataError("too_large")
	}
	if !utf8.ValidString(s.Value) {
		return "", dataError("invalid_utf8")
	}
	return s.Value, nil
}

var csvTableType = dataType(types.Array, dataType(types.Array, types.Text))

var byteArrayType = dataType(types.Array, types.U8)

var jsonValueType = types.FreshVariable()

var standardFunctions = []StandardFunction{
	unaryMath("mathSqrt", math.Sqrt),
	unaryMath("mathLog", naturalLog),
	unaryMath("mathSin", math.Sin),
	unaryMath("mathCos", math.Cos),
	unaryMath("mathTan", math.Tan),
	primitive("std:math", "mathPow", mathPow, resultOf(types.F64), types.F64, types.F64),
	primitive("std:bytes", "bytesEncodeUTF8", encodeUTF8, resultOf(byteArrayType), types.Text),
	primitive("std:bytes", "bytesDecodeUTF8", withBytes(decodeUTF8), resultOf(types.Text), byteArrayType),
	primitive("std:bytes", "bytesSHA256", withBytes(digestSHA256), resultOf(types.Text), byteArrayType),
	primitive("std:csv", "csvDecode", decodeCSV, resultOf(csvTableType), types.Text),
	primitive("std:csv", "csvEncode", encodeCSV, resultOf(types.Text), csvTableType),
	jsonPrimitive("jsonDecode", decodeJSON, jsonValueType, types.Text, jsonValueType),
	jsonPrimitive("jsonEncode", encodeJSON, types.Text, jsonValueType),
}
