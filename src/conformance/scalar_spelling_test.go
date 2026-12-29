package conformance

import (
	"strings"
	"testing"

	"monkey-go/src/ast"
	"monkey-go/src/engine"
	"monkey-go/src/typecheck"
	"monkey-go/src/types"
)

func TestConversionSpelling(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{`let s: String = string(42); s`, "42"},
		{`let int=fn(x){x+1}; let float=fn(x){x-1}; (int(1),i64(1),float(2),f64(2))`, "(2, 1, 1, 2.0)"},
		{`fn String(x) { x+1 }; fn string(x) { x-1 }; (String(41),string(43))`, "(42, 42)"},
		{`(["42"].map(int), [true].map(float), [false].map(string))`, "([42], [1.0], [false])"},
		{`type Name String; const x=Name("a"); const base=string(x); base`, "a"},
		{`type Id i64; const x=Id(42); const base=int(x); base`, "42"},
		{`type Amount f64; const x=Amount(1.5); const base=float(x); base`, "1.5"},
		{`let a:Array<i64>=[42]; let b:Tensor<i64,1>=a; let c:Array<i64>=b; c`, "[42]"},
		{`let a:Matrix<i64>=[42;]; let b:Tensor<i64,2>=a; let c:Matrix<i64>=b; c`, "[42;]"},
	} {
		checkValue(t, tc.source, tc.want)
	}
}

func TestRemovedStringConversion(t *testing.T) {
	got := compareChecked(t, `let x = String(42)`)
	if len(got.Diagnostics) != 1 {
		t.Fatalf("expected one diagnostic: %+v", got)
	}
	if d := got.Diagnostics[0]; d.Column != 9 || !strings.Contains(d.Message, "use string(value)") {
		t.Fatalf("missing migration hint at String: %+v", d)
	}
}

func TestConversionLowering(t *testing.T) {
	checked := engine.AnalyzeTypes("conversions.mk", `int(1); i64(1); float(1); f64(1); string(1)`)
	program, err := typecheck.LowerInterpreter(checked)
	if err != nil {
		t.Fatal(err, checked.Diagnostics)
	}
	for i, target := range []*types.Type{types.I64, types.I64, types.F64, types.F64, types.Text} {
		call := program.Statements[i].(*ast.ExpressionStatement).Expression.(*ast.CallExpression)
		if call.ConversionTarget != target {
			t.Errorf("%s: target %v, want %v", call, call.ConversionTarget, target)
		}
	}
}
