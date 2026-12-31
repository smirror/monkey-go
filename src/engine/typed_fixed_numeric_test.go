package engine

import (
	"math"
	"monkey-go/src/object"
	"testing"
)

func TestFixedWidthRuntimeValues(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "let min:i32=-2147483648; min", "-2147483648")
	executeTypedWant(t, s, "type(min)", "I32")
	executeTypedWant(t, s, "let byte:u8=255; type(byte)", "U8")
	executeTypedWant(t, s, "let word:u32=4294967295; type(word)", "U32")
	executeTypedWant(t, s, "let mut x:i32=20; x+=22; x", "42")
	executeTypedWant(t, s, "type(x)", "I32")
	executeTypedWant(t, s, "2*x", "84")
	executeTypedWant(t, s, "let a:i32=-7; a/3", "-2")
	executeTypedWant(t, s, "a%3", "-1")
	executeTypedWant(t, s, "let b:u32=7; b%3", "1")
	executeTypedWant(t, s, "word==4294967295", "true")
	executeTypedWant(t, s, "word<4294967296.0", "true")
	executeTypedWant(t, s, "byte==i32(255)", "true")
	executeTypedWant(t, s, "type(1)", "INTEGER")
	executeTypedWant(t, s, "type(1.0)", "FLOAT")
	for _, tc := range []struct{ source, want string }{
		{"min-1", "integer overflow"}, {"-min", "integer overflow"}, {"min/(-1)", "integer overflow"},
		{"byte+1", "integer overflow"}, {"let zero:u8=0; zero-1", "integer overflow"},
		{"word*word", "integer overflow"}, {"x/0", "division by zero"}, {"x%0", "modulo by zero"},
	} {
		typedFailureWant(t, s, tc.source, tc.want)
	}
	executeTypedWant(t, s, "min", "-2147483648")
	executeTypedWant(t, s, "let mut max:i32=2147483647; max", "2147483647")
	typedFailureWant(t, s, "max+=1", "integer overflow")
	executeTypedWant(t, s, "max", "2147483647")
}

func TestBinary32RoundingAndExactComparison(t *testing.T) {
	s := NewSession(Options{Typed: true})
	r := executeTypedWant(t, s, "let a:f32=0.1; a", "0.1")
	if value, ok := r.Value.(*object.Float32); !ok || value.Value != float32(0.1) {
		t.Fatal("not a binary32 value")
	}
	executeTypedWant(t, s, "type(a)", "F32")
	executeTypedWant(t, s, "a==0.1", "false")
	executeTypedWant(t, s, "a>0.1", "true")
	executeTypedWant(t, s, "let exact:f32=16777216; exact+1", "1.6777216e+07")
	executeTypedWant(t, s, "(exact+1)-exact", "0.0")
	executeTypedWant(t, s, "let n:f32=1.5; n*2.0", "3.0")
	executeTypedWant(t, s, "type(n/2)", "F32")
	executeTypedWant(t, s, "-n", "-1.5")
	r = executeTypedWant(t, s, "let z:f32=-0.0; z", "-0.0")
	if !math.Signbit(float64(r.Value.(*object.Float32).Value)) {
		t.Fatal("negative zero lost")
	}
	executeTypedWant(t, s, "let tiny:f32=1e-50; tiny", "0.0")
	typedFailureWant(t, s, "let huge:f32=3.0e38; huge*2", "non-finite float value")
	typedFailureWant(t, s, "n/0", "division by zero")
	executeTypedWant(t, s, "float(a)>0.1", "true")
	// This decimal lies just above a binary32 midpoint, but rounds to the
	// midpoint in binary64. Direct binary32 parsing must round upward.
	r = s.Execute("typed.mk", "let direct:f32=1.0000000596046448; direct")
	if len(r.Diagnostics) != 0 || r.Value.(*object.Float32).Value != math.Nextafter32(1, 2) {
		t.Fatal("decimal literal was double rounded", r.Diagnostics)
	}
}

func TestFixedConversions(t *testing.T) {
	s := NewSession(Options{Typed: true})
	for _, tc := range []struct{ source, want string }{
		{"i32(\"-2147483648\")", "-2147483648"}, {"u32(\"4294967295\")", "4294967295"},
		{"u8(255.9)", "255"}, {"u8(-0.9)", "0"}, {"i32(-1.9)", "-1"},
		{"u8(true)", "1"}, {"f32(false)", "0.0"}, {"f32(\"1.5\")", "1.5"},
		{"let n:i32=42; int(n)", "42"}, {"float(n)", "42.0"}, {"string(n)", "42"},
		{"string(f32(0.1))", "0.1"}, {"type(f32(16777217))", "F32"},
		{"type(u8(42))", "U8"},
	} {
		executeTypedWant(t, s, tc.source, tc.want)
	}
	for _, tc := range []struct{ source, want string }{
		{"u8(256)", "integer conversion overflow"}, {"u8(-1)", "integer conversion overflow"},
		{"u32(4294967296)", "integer conversion overflow"}, {"i32(2147483648)", "integer conversion overflow"},
		{"i32(\"x\")", "invalid integer string"}, {"f32(\"NaN\")", "invalid float string"},
		{"f32(\"1e40\")", "float conversion overflow"}, {"f32(1e40)", "non-finite float value"},
	} {
		typedFailureWant(t, s, tc.source, tc.want)
	}
}

func TestFixedValuesInCollectionsMethodsAndConstants(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "const bytes:Array<u8>=[1,2,255]; let mut a=bytes; a[0]+=41; (a,bytes)", "([42, 2, 255], [1, 2, 255])")
	executeTypedWant(t, s, "type(a.get(0).unwrapOr(u8(0)))", "U8")
	executeTypedWant(t, s, "let mut h:HashMap<u8,i32>={1:40}; h[1]+=2; h.get(1)", "Some(42)")
	executeTypedWant(t, s, "let h2:HashMap<i64,i64>={1:42}; h==h2", "true")
	executeTypedWant(t, s, "let n:u32=4294967295; [n,0,1.5,u8(1)].sort()", "[0, 1, 1.5, 4294967295]")
	executeTypedWant(t, s, "let mut m:Matrix<f32>=[1,2;3,4]; m[0,1]+=0.5; m", "[1.0, 2.5; 3.0, 4.0]")
	executeTypedWant(t, s, "type(m.get(0,1).unwrapOr(f32(0)))", "F32")
	executeTypedWant(t, s, "struct P{x:i32}; method P.next(mut self)->P{self.x+=1;self}; P{x:41}.next().x", "42")
	executeTypedWant(t, s, "enum E{A(u8)}; match E.A(42){E.A(n)=>type(n)}", "U8")
	executeTypedWant(t, s, "let id=fn<T>(x:T)->T{x}; type(id<u8>(42))", "U8")
	executeTypedWant(t, s, "const limit:u8=254; const next=limit+1; type(next)", "U8")
	executeTypedWant(t, s, "next", "255")
	executeTypedWant(t, s, "const rounded:f32=16777216; const rounded2=rounded+1; rounded2-rounded", "0.0")
	executeTypedWant(t, s, "const minimum:i32=-2147483648; type(minimum)", "I32")
	typedFailureWant(t, s, "const overflow=next+1", "constant evaluation: integer overflow")
	executeTypedWant(t, s, "next", "255")
	executeTypedWant(t, s, "let b:u8=42; match b{42.0=>1,_=>0}", "1")
}
