package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"testing"
)

func TestImplDeclarationSyntax(t *testing.T) {
	source := "impl Number: Reader { read(self) { self.value }; scale(mut self, n) { self.value * n } };"
	program := parseLocatedProgram(t, source+" let x=1;")
	if len(program.Statements)!=2 { t.Fatal("impl consumed next statement") }
	decl := program.Statements[0].(*ast.ImplStatement)
	if decl.Receiver.String()!="Number" || decl.Contract.Literal!="Reader" || len(decl.Methods)!=2 ||
		decl.Methods[0].Name.Literal!="read" || decl.Methods[1].Receiver.String()!="Number" ||
		!decl.Methods[1].Function.Parameters[0].Mutable {
		t.Fatal("impl header or methods lost")
	}
	checkSpanText(t,decl.Span(),source)
	clone:=ast.Modify(decl,func(node ast.Node) ast.Node{return node}).(*ast.ImplStatement)
	if clone==decl || clone.Methods[0]==decl.Methods[0] || clone.Methods[0].Function==decl.Methods[0].Function ||
		clone.Receiver==decl.Receiver || clone.Binding==decl.Binding {
		t.Fatal("impl syntax was not copied")
	}
}

func TestMalformedImplSyntax(t *testing.T) {
	for _, source := range []string{
		"impl Number Reader {}","impl Number: {}","impl Number: Reader {",
		"impl Number: Reader { let x=1 }","impl Number: Reader { Number.read(self) {1} }", "impl Number: Reader { method read(self) {1} }",
		"read(self) {1}","method Number.read(self)",
	} {
		p:=New(lexer.New(source));p.ParseProgram()
		if len(p.Diagnostics())==0 {t.Fatalf("accepted %q",source)}
	}
}
