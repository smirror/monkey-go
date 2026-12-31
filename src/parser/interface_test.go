package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"testing"
)

func TestInterfaceAndBoundSyntax(t *testing.T) {
	source := "interface Reader { read(self) -> i64, scale(self, p1: i64) -> i64 };"
	program := parseLocatedProgram(t, source+" let read=fn<T: Reader>(x:T)->i64{x.read()};")
	d := program.Statements[0].(*ast.InterfaceStatement)
	if d.Name.Literal != "Reader" || len(d.Methods) != 2 || d.Methods[0].Signature.String() != "fn() -> i64" || d.Methods[1].Signature.String() != "fn(i64) -> i64" {
		t.Fatal("interface signature not preserved")
	}
	checkSpanText(t, d.Span(), source)
	fn := program.Statements[1].(*ast.LetStatement).Value.(*ast.FunctionLiteral)
	bound := fn.TypeParameters[0]
	if bound.String() != "T: Reader" || bound.Constraint.Token.Literal != "Reader" {
		t.Fatal("constraint not preserved")
	}
	checkSpanText(t, bound.Span(), "T: Reader")
	program = parseLocatedProgram(t, "let f: fn<T: Reader>(T)->i64 = none()")
	if got := program.Statements[0].(*ast.LetStatement).Name.Annotation.String(); got != "fn<T: Reader>(T) -> i64" {
		t.Fatal(got)
	}
}

func TestInterfaceMethodSeparators(t *testing.T) {
	const source = "interface Reader {read(self) -> i64, scale(self, p1: i64) -> i64}"
	program := parseLocatedProgram(t, source)
	if got := program.Statements[0].String(); got != source {
		t.Fatal(got)
	}
}

func TestInterfaceCompositionSyntax(t *testing.T) {
	const source = "interface ReadAdder {lib.Reader, Adder}"
	node := parseLocatedProgram(t, source).Statements[0].(*ast.InterfaceStatement)
	if node.String() != source || len(node.Embedded) != 2 || len(node.Methods) != 0 {
		t.Fatal(node)
	}
	checkSpanText(t, node.Span(), source)
	checkSpanText(t, node.Embedded[0].Span(), "lib.Reader")
	checkSpanText(t, node.Embedded[1].Span(), "Adder")
	copy := ast.Modify(node, func(n ast.Node) ast.Node { return n }).(*ast.InterfaceStatement)
	if copy.Embedded[0] == node.Embedded[0] || copy.String() != source {
		t.Fatal("embedded name lost or shared")
	}
}

func TestMalformedInterfaceSyntax(t *testing.T) {
	for _, source := range []string{
		"interface I { A B }",
		"interface I { A + B }",
		"interface I { A; B }",
		"interface I { lib., B }",
		"interface I { A, B, }",
		"interface I { A, read(self)->i64 }",
		"interface I { read(self)->i64, A }",
		"interface I { method read()->i64 }",
		"interface I { fn read()->i64 }",
		"interface I { read(self) }",
		"interface I { read(self) -> i64 {42} }",
		"interface I { read<T>(self,x:T)->T }",
		"interface I { read( }",
		"interface I { read(lazy self) -> i64 }",
		"interface I { read() -> i64 }",
		"interface I { a(self)->i64 b(self)->i64 }",
		"interface I { a(self)->i64,",
		"fn<T:>() {}",
	} {
		p := New(lexer.New(source))
		p.ParseProgram()
		if len(p.Diagnostics()) == 0 {
			t.Fatalf("accepted %q", source)
		}
	}
}

func TestTypedInterfaceReceiver(t *testing.T) {
	checkDiagnostic(t, diagnosticCase{
		"interface I { get(self: Pt) -> i64 }",
		"interface method requires eager self without a type annotation",
		position(18, 1, 19), position(22, 1, 23),
	})
}
