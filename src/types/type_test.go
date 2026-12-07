package types

import "testing"

func applied(t *testing.T, kind Kind, args ...*Type) *Type {
	t.Helper()
	result, err := Apply(kind, args...)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func joined(t *testing.T, members ...*Type) *Type {
	t.Helper()
	result, err := Join(members...)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func callable(t *testing.T, params []Parameter, result *Type) *Type {
	t.Helper()
	fn, err := Callable(params, result)
	if err != nil {
		t.Fatal(err)
	}
	return fn
}

func TestNumericDescriptors(t *testing.T) {
	for _, tc := range []struct {
		kind              Kind
		bits              int
		signed, available bool
		name              string
	}{
		{Integer, 64, true, true, "i64"},
		{Integer, 32, true, true, "i32"},
		{Integer, 8, false, true, "u8"},
		{Integer, 32, false, true, "u32"},
		{Float, 32, false, true, "f32"},
		{Integer, 8, true, true, "i8"},
		{Integer, 16, true, true, "i16"},
		{Integer, 128, true, true, "i128"},
		{Integer, 16, false, true, "u16"},
		{Integer, 64, false, true, "u64"},
		{Integer, 128, false, true, "u128"},
		{Float, 16, false, false, "f16"},
		{Float, 64, false, true, "f64"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value, err := Numeric(tc.kind, tc.bits, tc.signed)
			if err != nil {
				t.Fatal(err)
			}
			assertNumericMetadata(t, value, tc.name, tc.bits)
			if value.Signed() != tc.signed || RuntimeNumeric(value) != tc.available {
				t.Fatal("wrong numeric metadata")
			}
		})
	}
}

func assertNumericMetadata(t *testing.T, value *Type, name string, bits int) {
	t.Helper()
	if value.String() != name || value.NumericWidth() != bits {
		t.Fatalf("wrong descriptor: %v", value)
	}
}

func TestInvalidNumericDescriptors(t *testing.T) {
	if _, err := Numeric(Integer, 7, true); err == nil {
		t.Fatal("invalid width accepted")
	}
	if _, err := Numeric(Float, 32, true); err == nil {
		t.Fatal("invalid signed float descriptor accepted")
	}
}

func TestTypeIdentityAndImmutability(t *testing.T) {
	args := []*Type{I64}
	a := applied(t, Array, args...)
	args[0] = Text
	a.Arguments()[0] = F64
	if !Equal(a, applied(t, Array, I64)) {
		t.Fatal("type arguments are not immutable")
	}
	if Equal(a, applied(t, Array, Text)) {
		t.Fatal("different array types compare equal")
	}
	params := []Parameter{{Type: I64, ByName: true}}
	fn := callable(t, params, Text)
	params[0].Type = Text
	fn.Parameters()[0].ByName = false
	if !Equal(fn, callable(t, []Parameter{{Type: I64, ByName: true}}, Text)) {
		t.Fatal("function type is not immutable")
	}
	if Equal(fn, callable(t, []Parameter{{Type: I64}}, Text)) {
		t.Fatal("lazy mode lost")
	}
}

func TestUnionNormalization(t *testing.T) {
	a := joined(t, I64, Text, NeverType, I64)
	b := joined(t, Text, joined(t, I64, NeverType))
	if !Equal(a, b) || a.String() != "Union<String,i64>" {
		t.Fatalf("noncanonical union: %v / %v", a, b)
	}
	if !Equal(joined(t, NeverType), NeverType) || !Equal(joined(t, I64, I64), I64) {
		t.Fatal("union failed to collapse")
	}
}

func TestAssignable(t *testing.T) {
	union := joined(t, I64, NoneType)
	option := applied(t, Option, I64)
	for _, tc := range []struct {
		from, to *Type
		want     bool
	}{
		{I64, union, true},
		{NoneType, union, true},
		{NoneType, option, true},
		{I64, option, false},
		{option, union, false},
		{union, I64, false},
		{I64, F64, false},
		{NeverType, Text, true},
		{applied(t, Ref, I64), applied(t, Ref, union), false},
		{applied(t, Array, I64), applied(t, Array, union), false},
		{FreshVariable(), I64, false},
	} {
		if got := Assignable(tc.from, tc.to); got != tc.want {
			t.Errorf("%v -> %v: %t, want %t", tc.from, tc.to, got, tc.want)
		}
	}
}

func TestInvalidConstructors(t *testing.T) {
	for _, kind := range []Kind{Array, HashMap, Option, Result, Ref, Tuple, Function, Invalid} {
		if _, err := Apply(kind); err == nil {
			t.Errorf("empty constructor %d accepted", kind)
		}
	}
	if _, err := Apply(Array, nil); err == nil {
		t.Fatal("nil type accepted")
	}
	if _, err := Join(nil); err == nil {
		t.Fatal("nil union member accepted")
	}
}

func TestInvalidTypeIdentity(t *testing.T) {
	for _, invalid := range []*Type{nil, {}} {
		if Concrete(invalid) {
			t.Fatal("invalid type considered concrete")
		}
		if Equal(invalid, invalid) {
			t.Fatal("invalid type considered equal")
		}
	}
}
