package typecheck_test

import (
	"monkey-go/src/ast"
	"monkey-go/src/engine"
	"strings"
	"testing"
)

func TestDefinedConstantTypes(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{`type Id u8;const a:Id=42;a`, "Id"},
		{`type Id u8;const a=Id(20);const b=a+22;b`, "Id"},
		{`type Id u8;const a=Id(42);const b=u8(a);b`, "u8"},
		{`type Name String;type Safe Name;const a:Safe="a";const b=a+"b";b`, "Safe"},
		{`type Name String;const a:Array<Name>=["a","b"];a`, "Array<Name>"},
		{`type Flag Bool;const a:Flag=true;const b=Bool(a);b`, "Bool"},
		{`type Name String;const x=Name("a");const s=string(x);s`, "String"},
		{`type Id i64;const x=Id(42);const i=int(x);i`, "i64"},
		{`type Score f64;const x=Score(1.5);const f=float(x);f`, "f64"},
		{`type Amount f32;const a:Amount=1.25;const b=a*2;b`, "Amount"},
		{`type Id i64;const a=Id(1);const b=a==1;b`, "Bool"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
}
func TestDefinedConstantRejections(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{`type Id u8;const a:Id=255;const b=a+1`, "constant evaluation: integer overflow"},
		{`type Id i64;const a=Id(1)/0`, "constant evaluation: division by zero"},
		{`type Id i64;let x=1;const a=Id(x)`, "previously declared constants"},
		{`type Id i64;const a=if false{Id(print(1))}else{Id(1)}`, "not allowed in a constant expression"},
		{`type Id i64;let Id=fn(x:i64){x};const a=Id(1)`, "not allowed in a constant expression"},
		{`const a=i64(42)`, "not allowed in a constant expression"},
		{`const a=int(42)`, "not allowed in a constant expression"},
		{`const a=string(42)`, "not allowed in a constant expression"},
		{`type Name String;fn string(x:Name){x};const s=string(Name("a"))`, "not allowed in a constant expression"},
		{`const a=if false{i64(42)}else{1}`, "not allowed in a constant expression"},
		{`type A i64;type B i64;const x=A(1);const y=B(x)`, "cannot convert"},
	} {
		t.Run(tc.source, func(t *testing.T) { reject(t, tc.source, tc.want) })
	}
}
func TestDefinedConstantConcatenationLimit(t *testing.T) {
	s := strings.Repeat("x", 40000)
	reject(t, `type Label String;const a:Label="`+s+`";const b=a+a;`, "constant string exceeds evaluation limit")
}
func TestFrozenDefinedConstantTreeIsIndependent(t *testing.T) {
	r := engine.AnalyzeTypes("const.mk", `type Name String;const a:Name="a";a`)
	if r.Next == nil {
		t.Fatal(r.Diagnostics)
	}
	node := r.Analysis.Program.Statements[1].(*ast.LetStatement)
	first, ok := r.ConstantInitializer(node)
	if !ok {
		t.Fatal("missing constant")
	}
	first.(*ast.CallExpression).Arguments[0].(*ast.StringLiteral).Value = "changed"
	second, ok := r.ConstantInitializer(node)
	if !ok || second.(*ast.CallExpression).Arguments[0].(*ast.StringLiteral).Value != "a" {
		t.Fatal("frozen constant mutated")
	}
}
