package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"testing"
)

func TestShorthandImplReceivers(t *testing.T) {
	for _, source := range []string{"[i64]", "[[i64]]", "(i64, String)", "{String:i64}"} {
		program := parseLocatedProgram(t, "impl "+source+": Sized {}")
		decl := program.Statements[0].(*ast.ImplStatement)
		if len(decl.ReceiverParameters) != 0 || decl.Contract.String() != "Sized" {
			t.Fatal(decl)
		}
		checkSpanText(t, decl.Receiver.Span(), source)
	}
	for _, source := range []string{"impl[0]", "impl<i64>(1)", "impl(x)", "impl{x:1}"} {
		p := parseLocatedProgram(t, source)
		if _, ok := p.Statements[0].(*ast.ExpressionStatement); !ok {
			t.Fatal(source)
		}
	}
}

func TestImplDeclarationSyntax(t *testing.T) {
	source := "impl Number: Reader { read(self) { self.value }; scale(mut self, n) { self.value * n } };"
	program := parseLocatedProgram(t, source+" let x=1;")
	if len(program.Statements) != 2 {
		t.Fatal("impl consumed next statement")
	}
	decl := program.Statements[0].(*ast.ImplStatement)
	if decl.Receiver.String() != "Number" || decl.Contract.Token.Literal != "Reader" || len(decl.Methods) != 2 ||
		decl.Methods[0].Name.Literal != "read" || decl.Methods[1].Receiver.String() != "Number" ||
		!decl.Methods[1].Function.Parameters[0].Mutable {
		t.Fatal("impl header or methods lost")
	}
	checkSpanText(t, decl.Span(), source)
	clone := ast.Modify(decl, func(node ast.Node) ast.Node { return node }).(*ast.ImplStatement)
	if clone == decl || clone.Methods[0] == decl.Methods[0] || clone.Methods[0].Function == decl.Methods[0].Function ||
		clone.Receiver == decl.Receiver || clone.Binding == decl.Binding {
		t.Fatal("impl syntax was not copied")
	}
}

func TestMalformedImplSyntax(t *testing.T) {
	for _, source := range []string{
		"impl Number Reader {}", "impl Number: {}", "impl Number: Reader {",
		"impl Number: Reader { let x=1 }", "impl Number: Reader { Number.read(self) {1} }", "impl Number: Reader { method read(self) {1} }",
		"read(self) {1}", "method Number.read(self)",
	} {
		p := New(lexer.New(source))
		p.ParseProgram()
		if len(p.Diagnostics()) == 0 {
			t.Fatalf("accepted %q", source)
		}
	}
}

func TestQualifiedContractSyntax(t *testing.T) {
	p := parseLocatedProgram(t, "impl Number: lib.Reader { read(self){self.value} }; fn read<T:lib.Reader>(x:T){x.read()}; fn twice<T:lib.Reader>(x:T){x.read()*2}")
	decl := p.Statements[0].(*ast.ImplStatement)
	if decl.Contract.String() != "lib.Reader" {
		t.Fatal(decl.Contract)
	}
	clone := ast.Modify(decl, func(node ast.Node) ast.Node { return node }).(*ast.ImplStatement)
	if clone.Contract == decl.Contract || clone.Contract.String() != "lib.Reader" {
		t.Fatal("contract copy lost")
	}
	for _, stmt := range p.Statements[1:] {
		fn := stmt.(*ast.LetStatement).Value.(*ast.FunctionLiteral)
		if fn.TypeParameters[0].Constraint.String() != "lib.Reader" {
			t.Fatal("qualified bound lost")
		}
	}
}

func TestGenericImplSyntax(t *testing.T) {
	p := parseLocatedProgram(t, "impl<T> Box<T>: Reader { read(self){42} }")
	n := p.Statements[0].(*ast.ImplStatement)
	if len(n.ReceiverParameters) != 1 || n.ReceiverParameters[0].String() != "T" || len(n.Methods[0].ReceiverParameters) != 1 {
		t.Fatal("impl receiver binders lost")
	}
	clone := ast.Modify(n, func(n ast.Node) ast.Node { return n }).(*ast.ImplStatement)
	if clone.ReceiverParameters[0] == n.ReceiverParameters[0] || clone.Methods[0].ReceiverParameters[0] == n.Methods[0].ReceiverParameters[0] {
		t.Fatal("impl binder copy lost")
	}
}
