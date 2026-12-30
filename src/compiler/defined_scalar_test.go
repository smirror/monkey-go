package compiler_test

import (
	"monkey-go/src/compiler"
	"monkey-go/src/engine"
	"monkey-go/src/vm"
	"testing"
)

func TestDefinedScalarBackendParity(t *testing.T) {
	for _, source := range []string{
		"type Wrapped Array<i64>; Wrapped([1])",
		"type Bytes Array<u8>; type Data Bytes; underlying(Bytes(Data(Bytes([1,255]))))",
		"type Coordinates Tuple<i64,i64>; const c=Coordinates((1,2)); underlying(c)",
		"type Weights Matrix<i64>; underlying(Weights([1,2;3,4]))",
		"type UserId i64; let a:UserId=20; a+22",
		"type Flag Bool; let f:Flag=true; f==true",
		"type Email String; let e:Email=\"a\"; e+\"b\"",
		"type Money f64; let x:Money=-2; x+1",
		"type Byte u8; type Score Byte; let s:Score=20; s+22",
		"type Wide u128; let w:Wide=18446744073709551616; w+1",
		"type Small f32; let s:Small=1.25; s*2",
		"type UserId i64; let a:UserId=42; i64(a)",
		"type Score u8; type Verified Score; let a:Verified=42; u8(Score(a))",
		"type UserId i64; const n:UserId=42; n",
		"type A i64; type B i64; let h={A(1):42,B(1):9,1:7}; h[A(1)]",
		"type A i64; type B i64; [A(1)]==[B(1)]",
		"type Id i64; fn next(x:Id)->Id{x+1}; next(Id(41))",
	} {
		t.Run(source, func(t *testing.T) {
			p, reports := compiler.Compile(engine.AnalyzeTypes("defined.mk", source))
			if len(reports) != 0 {
				t.Fatal(reports)
			}
			got := vm.Run(p)
			want := engine.NewSession(engine.Options{Typed: true}).Execute("defined.mk", source)
			if len(got.Diagnostics) != 0 || len(want.Diagnostics) != 0 {
				t.Fatal(got.Diagnostics, want.Diagnostics)
			}
			// Independent analyses allocate different nominal identities. Compare
			// the stable external representation; identity is tested inside a
			// single execution by the hash and equality cases above.
			if got.Value.Type() != want.Value.Type() || got.Value.Inspect() != want.Value.Inspect() {
				t.Fatalf("VM %v; interpreter %v", got.Value, want.Value)
			}
		})
	}
}

func TestDefinedScalarBackendErrors(t *testing.T) {
	source := "type Byte u8; let b:Byte=255; b+1"
	p, reports := compiler.Compile(engine.AnalyzeTypes("defined.mk", source))
	if len(reports) != 0 {
		t.Fatal(reports)
	}
	got := vm.Run(p)
	want := engine.NewSession(engine.Options{Typed: true}).Execute("defined.mk", source)
	if len(got.Diagnostics) != 1 || len(want.Diagnostics) != 1 || got.Diagnostics[0].Message != want.Diagnostics[0].Message {
		t.Fatal(got.Diagnostics, want.Diagnostics)
	}
}
