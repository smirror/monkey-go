package builtin

import (
	"math"
	"monkey-go/src/object"
	"monkey-go/src/types"
	"strings"
	"testing"
)

func TestStandardFunctionBoundary(t *testing.T) {
	seen := make(map[string]bool)
	for fn := range StandardFunctions() {
		if seen[fn.Name] {
			t.Fatal("duplicate standard function", fn.Name)
		}
		seen[fn.Name] = true
		checkPrimitiveArguments(t, fn)
	}
}

func checkPrimitiveArguments(t *testing.T, fn StandardFunction) {
	t.Helper()
	if fn.Value == nil || fn.Signature == nil {
		t.Fatal("incomplete standard function", fn.Name)
	}
	if _, ok := fn.Value.Fn().(*object.Error); !ok {
		t.Fatal(fn.Name, "accepted missing arguments")
	}
	signature := fn.Signature
	if signature.Kind() == types.Quantified {
		signature = signature.Arguments()[0]
	}
	args := make([]object.Object, len(signature.Parameters()))
	for i, p := range signature.Parameters() {
		args[i] = &object.Integer{Value: 42}
		if p.Type == types.I64 {
			args[i] = &object.String{Value: "42"}
		}
	}
	if _, ok := fn.Value.Fn(args...).(*object.Error); !ok {
		t.Fatal(fn.Name, "accepted wrong runtime types")
	}
}

func TestMathHostBoundary(t *testing.T) {
	sqrt := unaryMath("sqrt", math.Sqrt).Value.Fn
	for _, x := range []float64{math.Inf(-1), math.Inf(1), math.NaN()} {
		v := &object.Float{Value: x}
		for _, result := range []object.Object{sqrt(v), mathPow(v, &object.Float{}), mathPow(&object.Float{}, v)} {
			if result.Inspect() != "Err(non_finite)" {
				t.Fatal(result)
			}
		}
	}
}

func TestStandardResults(t *testing.T) {
	num := func(x float64) *object.Float { return &object.Float{Value: x} }
	logarithm := unaryMath("mathLog", naturalLog).Value.Fn
	for _, tc := range []struct {
		result object.Object
		want   string
	}{
		{logarithm(num(1)), "Ok(0.0)"},
		{logarithm(num(0)), "Err(domain)"},
		{mathPow(num(0), num(-1)), "Err(domain)"},
		{mathPow(num(-2), num(0.5)), "Err(domain)"},
		{mathPow(num(2), num(1024)), "Err(overflow)"},
		{mathPow(num(2), num(-1075)), "Ok(0.0)"},
		{digestSHA256(nil), "Ok(e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855)"},
		{decodeUTF8([]byte{0xc0, 0x80}), "Err(invalid_utf8)"},
		{decodeCSV(&object.String{Value: "one,two\nother"}), "Err(row_width)"},
		{decodeCSV(&object.String{Value: "a,b\r\n\"c,d\",\"e\"\"f\""}), "Ok([[a, b], [c,d, e\"f]])"},
		{decodeCSV(&object.String{Value: "\""}), "Err(invalid_csv)"},
	} {
		if got := tc.result.Inspect(); got != tc.want {
			t.Errorf("got %q want %q", got, tc.want)
		}
	}
}

func TestStandardByteLimits(t *testing.T) {
	text := strings.Repeat("é", maxDataBytes/2)
	input := &object.String{Value: text}
	encoded, ok := encodeUTF8(input).(*object.Result).Get()
	if !ok || encoded.(*object.Array).Len() != maxDataBytes {
		t.Fatal("wrong byte count")
	}
	decoded, ok := withBytes(decodeUTF8)(encoded).(*object.Result).Get()
	if !ok || decoded.(*object.String).Value != text {
		t.Fatal("UTF-8 round trip failed")
	}
	large := &object.Array{Elements: make([]object.Object, maxDataBytes+1)}
	for _, result := range []object.Object{encodeUTF8(&object.String{Value: text + "a"}), withBytes(decodeUTF8)(large), withBytes(digestSHA256)(large)} {
		if result.Inspect() != "Err(too_large)" {
			t.Fatal(result)
		}
	}
}

func TestInvalidUTF8(t *testing.T) {
	bad := &object.String{Value: "\xff"}
	for _, result := range []object.Object{encodeUTF8(bad), decodeCSV(bad), encodeCSV(&object.Array{Elements: []object.Object{stringArray([]string{bad.Value})}})} {
		if result.Inspect() != "Err(invalid_utf8)" {
			t.Fatal(result)
		}
	}
}

func TestStandardByteStorage(t *testing.T) {
	for _, mode := range []object.ArrayStorageMode{object.BoxedArrays, object.ChunkedArrays, object.PackedArrays, object.AdaptiveArrays} {
		arg := object.NewArrayWithStorage([]object.Object{byteValues[0], byteValues[0xC3], byteValues[0xA9]}, mode)
		if got := withBytes(decodeUTF8)(arg).Inspect(); got != "Ok(\x00é)" {
			t.Fatal(mode, got)
		}
	}
	invalid := &object.Array{Elements: []object.Object{&object.Integer{Value: 1}}}
	if _, ok := withBytes(decodeUTF8)(invalid).(*object.Error); !ok {
		t.Fatal("i64 accepted as a byte")
	}
}

func TestCSVLimits(t *testing.T) {
	largeRow := &object.Array{Elements: make([]object.Object, maxDataItems+1)}
	table := func(row object.Object) object.Object { return &object.Array{Elements: []object.Object{row}} }
	for _, result := range []object.Object{
		decodeCSV(&object.String{Value: strings.Repeat(",", maxDataItems)}),
		encodeCSV(table(largeRow)),
		encodeCSV(table(stringArray([]string{strings.Repeat("x", maxDataBytes), "a"}))),
		encodeCSV(table(stringArray([]string{strings.Repeat("\"", maxDataBytes/2)}))),
	} {
		if result.Inspect() != "Err(too_large)" {
			t.Fatal(result)
		}
	}
	if _, ok := encodeCSV(table(&object.String{})).(*object.Error); !ok {
		t.Fatal("accepted scalar row")
	}
	if got := encodeCSV(table(stringArray([]string{""}))).Inspect(); got != "Ok(\"\"\n)" {
		t.Fatalf("%q", got)
	}
}
