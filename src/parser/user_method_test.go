package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"testing"
)

func TestQualifiedMethodDeclarationSyntax(t *testing.T) {
	source := "method Point.move(mut self, dx:i64) -> Point { self.x += dx; self };"
	program := parseLocatedProgram(t, source+" let p=1;")
	if len(program.Statements) != 2 {
		t.Fatal("method consumed next statement")
	}
	m := program.Statements[0].(*ast.MethodStatement)
	if m.Receiver.String() != "Point" || m.Name.Literal != "move" || len(m.Function.Parameters) != 2 || !m.Function.Parameters[0].Mutable || m.Function.ReturnType.String() != "Point" {
		t.Fatal("method header lost")
	}
	checkSpanText(t, m.Span(), source)
	if m.Binding.Value == "move" || m.Binding.Value == "Point" {
		t.Fatal("method must use a private binding")
	}
	for _, source := range []string{"method P.() {}", "method P.move(", "method P move(self) {}", "method P.move(self)"} {
		p := New(lexer.New(source))
		p.ParseProgram()
		if len(p.Errors()) == 0 {
			t.Fatalf("accepted %q", source)
		}
	}
}

func TestGenericReceiverAndMethodSyntax(t *testing.T) {
	p := parseLocatedProgram(t, "method<T> Box<T>.map<U>(self,f:fn(T)->U)->Box<U>{Box<U>{value:f(self.value)}}")
	m := p.Statements[0].(*ast.MethodStatement)
	if len(m.ReceiverParameters) != 1 || m.ReceiverParameters[0].String() != "T" || len(m.Function.TypeParameters) != 1 || m.Function.TypeParameters[0].String() != "U" {
		t.Fatal("receiver/method binders lost")
	}
	clone := ast.Modify(m, func(n ast.Node) ast.Node { return n }).(*ast.MethodStatement)
	if clone.ReceiverParameters[0] == m.ReceiverParameters[0] {
		t.Fatal("receiver binders were not copied")
	}
	p = parseLocatedProgram(t, "let method=[1]; let impl=[2]; method[0]; impl[0]")
	if len(p.Statements) != 4 {
		t.Fatal("contextual names broke indexing")
	}
}
