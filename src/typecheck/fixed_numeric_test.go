package typecheck_test

import (
	"monkey-go/src/ast"
	"monkey-go/src/engine"
	"monkey-go/src/typecheck"
	"monkey-go/src/types"
	"testing"
)

func TestFixedNumericInference(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"let a:i32=-2147483648; a", "i32"},
		{"let mask:u32=0xff00; mask >> 8", "u32"},
		{"~0 & (1 << 5) | u16(1)", "u16"},
		{"let mut a:u128=1<<127; a >>= 1; a|=~0; a", "u128"},
		{"type Flags u8;const m:Flags=1<<2;let mut a:Flags=1;a|=m;~a", "Flags"},
		{"let a:u8=255; a", "u8"},
		{"let a:u32=4294967295; a", "u32"},
		{"let a:f32=0.1; a", "f32"},
		{"let a:f32=42; a", "f32"},
		{"let a:f32=-0.1; a", "f32"},
		{"let a:i32=1; a+2", "i32"},
		{"let a:i32=1; 2+a", "i32"},
		{"let a:f32=1; a+0.5", "f32"},
		{"let mut a:u8=10; a-=1; a", "u8"},
		{"let a:i32=1; let b:f64=2.0; a<b", "Bool"},
		{"let a:u32=4294967295; a==4294967295", "Bool"},
		{"let a:i32=1; int(a)", "i64"},
		{"let a:f32=0.1; float(a)", "f64"},
		{"u8(42)", "u8"},
		{"u8(42)", "u8"},
		{"i32(\"-42\")", "i32"},
		{"f32(16777217)", "f32"},
		{"let a: Array<u8>=[1,255]; a.sort()", "Array<u8>"},
		{"let a: Matrix<f32>=[1,2;3,4]; a", "Matrix<f32>"},
		{"let mut h:HashMap<u8,i32>={1:42}; h[2]=7; h.get(1)", "Option<i32>"},
		{"let mut a:Array<i32>=[1]; a[0]+=1; a", "Array<i32>"},
		{"struct P{x:i32}; method P.next(mut self)->P{self.x+=1;self}; P{x:1}.next().x", "i32"},
		{"enum E{A(u8)}; match E.A(42){E.A(n)=>n}", "u8"},
		{"let id=fn<T>(x:T)->T{x}; id<u8>(42)", "u8"},
		{"const a:u8=42; const b=a+1; b", "u8"},
		{"const a:f32=16777216; const b=a+1; b", "f32"},
		{"let a:u8=42; match a{42=>1,_=>0}", "i64"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
}

func TestFixedNumericRejections(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"let a:i32=2147483648", "integer literal out of range for i32"},
		{"let a:i32=-2147483649", "integer literal out of range for i32"},
		{"let a:u8=-1", "integer literal out of range for u8"},
		{"let a:u8=256", "integer literal out of range for u8"},
		{"let a:u8=1; a << 256", "integer literal out of range for u8"},
		{"let a:u8=1; let b=2; a | b", "operator | is not defined"},
		{"let a:u8=1; a & (1+2)", "operator & is not defined"},
		{"let a:u8=1; a ^ i8(1)", "operator ^ is not defined"},
		{"let a:u32=4294967296", "integer literal out of range for u32"},
		{"let a:f32=3.5e38", "float literal out of range for f32"},
		{"let a:f32=16777217", "not exactly representable as f32"},
		{"let a=1; let b:i32=a", "cannot assign i64 to i32"},
		{"let a:i32=1; let b:i64=a", "cannot assign i32 to i64"},
		{"let a:f32=1; let b:f64=a", "cannot assign f32 to f64"},
		{"let a:f64=1; let b:f32=a", "cannot assign f64 to f32"},
		{"let a:i32=1+2", "cannot assign i64 to i32"},
		{"let a:i32=1.0", "cannot assign f64 to i32"},
		{"let a:i32=1; let b=2; a+b", "operator + is not defined"},
		{"let a:f32=1; let b:f64=2; a+b", "operator + is not defined"},
		{"let a:u8=1; -a", "operator - is not defined"},
		{"let a:u8=1; a+256", "integer literal out of range for u8"},
		{"let a:f32=1; a%1", "operator % is not defined"},
		{"u8([])", "cannot convert"},
		{"u8(1,2)", "wrong number of arguments"},
		{"u8.from", "no value member"},
		{"u8.foo(1)", "unknown type member"},
		{"let u8=1; u8(1)", "cannot call i64"},
		{"let a:i32=1; [1][a]", "cannot assign i32 to i64"},
		{"let a:HashMap<f32,i64>={}", "key type must be hashable"},
		{"const a:u8=255; const b=a+1;", "constant evaluation: integer overflow"},
		{"let a:u8=1; match a{256=>1,_=>0}", "unreachable or incompatible"},
		{"let a:f32=0.1; match a{0.1=>1,_=>0}", "unreachable or incompatible"},
	} {
		t.Run(tc.source, func(t *testing.T) { reject(t, tc.source, tc.want) })
	}
}

func TestFixedLiteralLoweringPreservesSource(t *testing.T) {
	checked := engine.AnalyzeTypes("fixed.mk", "let a:i32=-2147483648; let b:f32=0.1; a")
	if len(checked.Diagnostics) != 0 {
		t.Fatal(checked.Diagnostics)
	}
	source := checked.Analysis.Program
	original := source.Statements[0].(*ast.LetStatement).Value
	if _, ok := original.(*ast.PrefixExpression); !ok {
		t.Fatal("source syntax rewritten")
	}
	lowered, err := typecheck.LowerInterpreter(checked)
	if err != nil {
		t.Fatal(err)
	}
	a := lowered.Statements[0].(*ast.LetStatement).Value.(*ast.FixedLiteral)
	b := lowered.Statements[1].(*ast.LetStatement).Value.(*ast.FixedLiteral)
	if !types.Equal(a.Descriptor, types.I32) || a.Integer.String() != "-2147483648" || a.Span() != original.Span() || !types.Equal(b.Descriptor, types.F32) || b.Float != float32(0.1) {
		t.Fatal("numeric literal was not lowered exactly")
	}
}
