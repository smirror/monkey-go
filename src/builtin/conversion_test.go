package builtin

import (
	"math"
	"monkey-go/src/diagnostic"
	"monkey-go/src/object"
	"strconv"
	"testing"
)

func assertType(t *testing.T, value object.Object, want object.ObjectType) {
	t.Helper()
	if got := value.Type(); got != want {
		t.Fatalf("type = %s, want %s", got, want)
	}
}

func assertValue(t *testing.T, value object.Object, kind object.ObjectType, want string) {
	t.Helper()
	assertType(t, value, kind)
	if got := value.Inspect(); got != want {
		t.Fatalf("value = %q, want %q", got, want)
	}
}

func assertError(t *testing.T, value object.Object, want string) {
	t.Helper()
	err, ok := value.(*object.Error)
	if !ok {
		t.Fatalf("expected error, got %T", value)
	}
	if err.Kind != diagnostic.Runtime {
		t.Fatalf("kind = %s", err.Kind)
	}
	if err.Message != want {
		t.Fatalf("message = %q, want %q", err.Message, want)
	}
}

func TestTypeOf(t *testing.T) {
	for _, value := range []object.Object{
		&object.Integer{}, &object.Float{}, &object.Boolean{}, &object.String{},
		&object.Null{}, &object.Unit{}, &object.Array{}, &object.HashMap{}, &object.Range{},
		&object.Function{}, &object.Builtin{}, &object.Macro{},
	} {
		assertValue(t, TypeOf(value), object.STRING_OBJ, string(value.Type()))
	}
}

func TestIntegerConversions(t *testing.T) {
	for _, tc := range []struct {
		value object.Object
		want  string
	}{
		{&object.Integer{Value: math.MinInt64}, "-9223372036854775808"},
		{&object.Float{Value: 3.99}, "3"},
		{&object.Float{Value: -3.99}, "-3"},
		{&object.Float{Value: -0x1p63}, "-9223372036854775808"},
		{&object.Float{Value: math.Nextafter(0x1p63, 0)}, "9223372036854774784"},
		{&object.Boolean{Value: true}, "1"},
		{&object.Boolean{Value: false}, "0"},
		{&object.String{Value: "+0012"}, "12"},
		{&object.String{Value: "-9223372036854775808"}, "-9223372036854775808"},
		{&object.String{Value: "9223372036854775807"}, "9223372036854775807"},
	} {
		assertValue(t, Int(tc.value), object.INTEGER_OBJ, tc.want)
	}
}

func TestIntegerStringErrors(t *testing.T) {
	for _, input := range []string{"", "1.0", "0x10", "1_000", " 1", "1 ", "１２", "true", "1e3", "+"} {
		assertError(t, Int(&object.String{Value: input}), "invalid integer string: "+strconv.Quote(input))
	}
	for _, input := range []string{"9223372036854775808", "-9223372036854775809"} {
		assertError(t, Int(&object.String{Value: input}), "integer conversion overflow")
	}
}

func TestFloatToIntegerBounds(t *testing.T) {
	for _, value := range []float64{0x1p63, math.Nextafter(-0x1p63, math.Inf(-1)), math.MaxFloat64} {
		assertError(t, Int(&object.Float{Value: value}), "integer conversion overflow")
	}
}

func TestFloatConversions(t *testing.T) {
	for _, tc := range []struct {
		value object.Object
		want  float64
	}{
		{&object.Float{Value: 1.25}, 1.25},
		{&object.Integer{Value: 1}, 1},
		{&object.Integer{Value: 9007199254740993}, 9007199254740992},
		{&object.Boolean{Value: true}, 1},
		{&object.Boolean{Value: false}, 0},
		{&object.String{Value: "+1.25e2"}, 125},
		{&object.String{Value: "0012"}, 12},
		{&object.String{Value: "-0.0"}, math.Copysign(0, -1)},
		{&object.String{Value: "5e-324"}, math.SmallestNonzeroFloat64},
		{&object.String{Value: "-1e-999"}, math.Copysign(0, -1)},
	} {
		assertFloat(t, Float(tc.value), tc.want)
	}
}

func assertFloat(t *testing.T, result object.Object, want float64) {
	t.Helper()
	value, ok := result.(*object.Float)
	if !ok {
		t.Fatalf("expected float, got %T", result)
	}
	if math.Float64bits(value.Value) != math.Float64bits(want) {
		t.Fatalf("float = %g, want %g", value.Value, want)
	}
}

func TestFloatStringErrors(t *testing.T) {
	for _, input := range []string{"", "NaN", "Inf", "-Inf", "0x1p2", "1_000", ".5", "1.", " 1", "1 ", "1e+", "１２", "true"} {
		assertError(t, Float(&object.String{Value: input}), "invalid float string: "+strconv.Quote(input))
	}
	for _, input := range []string{"1e309", "-1e999"} {
		assertError(t, Float(&object.String{Value: input}), "float conversion overflow")
	}
}

func TestStringConversions(t *testing.T) {
	for _, tc := range []struct {
		value object.Object
		want  string
	}{
		{&object.Integer{Value: -42}, "-42"},
		{&object.Boolean{Value: true}, "true"},
		{&object.Boolean{Value: false}, "false"},
		{&object.Float{Value: 1}, "1.0"},
		{&object.Float{Value: math.Copysign(0, -1)}, "-0.0"},
		{&object.String{Value: "日本\n語"}, "日本\n語"},
	} {
		assertValue(t, String(tc.value), object.STRING_OBJ, tc.want)
	}
}

func TestFloatFormattingRoundTrip(t *testing.T) {
	for _, v := range []float64{
		0, math.Copysign(0, -1), 0.1, -1.25, math.MaxFloat64,
		math.SmallestNonzeroFloat64, 1e20,
	} {
		assertFloat(t, Float(String(&object.Float{Value: v})), v)
	}
}

func TestNonFiniteHostValues(t *testing.T) {
	for _, v := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		value := &object.Float{Value: v}
		for _, convert := range []object.BuiltinFunction{Int, Float, String} {
			assertError(t, convert(value), "non-finite float value")
		}
	}
}

func TestUnsupportedConversions(t *testing.T) {
	for _, value := range []object.Object{
		&object.Null{}, &object.Unit{}, &object.Array{}, &object.HashMap{},
		&object.Function{}, &object.Builtin{}, &object.Range{},
	} {
		assertError(t, Int(value), "cannot convert "+string(value.Type())+" to INTEGER")
		assertError(t, Float(value), "cannot convert "+string(value.Type())+" to FLOAT")
		assertError(t, String(value), "cannot convert "+string(value.Type())+" to STRING")
	}
}

func TestConversionArity(t *testing.T) {
	for _, tc := range []struct {
		name string
		fn   object.BuiltinFunction
	}{
		{"type", TypeOf}, {"int", Int}, {"float", Float}, {"string", String},
	} {
		value := &object.Integer{}
		assertError(t, tc.fn(), "wrong number of arguments to `"+tc.name+"`. got=0, want=1")
		assertError(t, tc.fn(value, value), "wrong number of arguments to `"+tc.name+"`. got=2, want=1")
	}
}
