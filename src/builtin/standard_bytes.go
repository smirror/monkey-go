package builtin

import (
	"crypto/sha256"
	"encoding/hex"
	"monkey-go/src/object"
	"monkey-go/src/types"
	"unicode/utf8"
)

// u8 values are immutable. Only the array of references belongs to the caller.
var byteValues = func() [256]*object.FixedInteger {
	var out [256]*object.FixedInteger
	for i := range out {
		out[i], _ = object.NewFixedInteger(types.U8, int64(i))
	}
	return out
}()

func encodeUTF8(args ...object.Object) object.Object {
	s, failure := inputText(args[0])
	if failure != nil {
		return failure
	}
	return Ok(byteArray(s))
}

func byteArray[T string | []byte](s T) *object.Array {
	values := make([]object.Object, len(s))
	for i := range values {
		values[i] = byteValues[s[i]]
	}
	return &object.Array{Elements: values}
}

func withBytes(fn func([]byte) object.Object) object.BuiltinFunction {
	return func(args ...object.Object) object.Object {
		items, ok := args[0].(*object.Array)
		if !ok {
			return runtimeError("expected Array[u8]")
		}
		if items.Len() > maxDataBytes {
			return dataError("too_large")
		}
		data := make([]byte, items.Len())
		for i := range data {
			v, _ := items.At(int64(i))
			n, valid := object.IntegerNumber(v)
			if !valid || !types.Equal(object.NumberDescriptor(v), types.U8) {
				return runtimeError("expected u8 at index %d", i)
			}
			data[i] = byte(n)
		}
		return fn(data)
	}
}

func decodeUTF8(data []byte) object.Object {
	if !utf8.Valid(data) {
		return dataError("invalid_utf8")
	}
	return Ok(&object.String{Value: string(data)})
}

func digestSHA256(data []byte) object.Object {
	sum := sha256.Sum256(data)
	return Ok(&object.String{Value: hex.EncodeToString(sum[:])})
}
