package parser

import (
	"strings"
	"testing"

	"monkey-go/src/ast"
	"monkey-go/src/lexer"
)

func TestExplicitImplKeepsReceiverSyntax(t *testing.T) {
	const source = `impl<U: Reader> Box<U> { read(self) { self.value.read() } }`
	program := parseLocatedProgram(t, source)
	decl := program.Statements[0].(*ast.ImplStatement)
	clone := ast.Modify(decl, func(n ast.Node) ast.Node { return n }).(*ast.ImplStatement)
	if !strings.HasPrefix(clone.String(), "impl<U: Reader> Box<U> {") {
		t.Fatalf("lost explicit receiver: %s", clone)
	}
	if clone.ReceiverParameters[0] == decl.ReceiverParameters[0] {
		t.Fatal("shared receiver parameter in AST copy")
	}
	method := clone.Members[0].(*ast.MethodStatement)
	checkSpanText(t, method.Receiver.Span(), "Box<U>")
	checkSpanText(t, method.ReceiverParameters[0].Span(), "U: Reader")
	checkSpanText(t, method.Name.Span, "read")
	if clone.String() != program.String() {
		t.Fatal("copy changed the receiver declaration")
	}
}

func TestImplMemberKinds(t *testing.T) {
	program := parseLocatedProgram(t, `impl Box {
		const LIMIT = 42;
		make() { Box.LIMIT }
		get(self: Box) { self.value }
		read(self) { self.value }
	}`)
	members := program.Statements[0].(*ast.ImplStatement).Members
	if len(members) != 4 || !members[0].(*ast.LetStatement).Constant {
		t.Fatalf("lost associated constant: %v", members)
	}
	for i, name := range []string{"make", "get"} {
		decl := members[i+1].(*ast.LetStatement)
		if decl.Constant || decl.AssociatedName.Literal != name {
			t.Fatalf("wrong associated binding: %v", decl)
		}
	}
	if method := members[3].(*ast.MethodStatement); method.Name.Literal != "read" {
		t.Fatal(method)
	}
}

func TestMalformedImplPrefix(t *testing.T) {
	for _, source := range []string{
		`impl<T,T> Box<T> { f(self) {} }`, `impl Box<i64, {}`,
		`impl Box: lib. {}`, `impl Box { const = 42 }`,
		`impl Box { fn read(self) {} }`, `impl Box { fn make() {} }`,
		`impl Box: Reader { fn read(self) {} }`, `impl Box { fn const X = 1 }`,
		`impl<T> Box<T> { fn read(self) {} }`, `impl Box<i64> { fn read(self) {} }`,
	} {
		p := New(lexer.New(source))
		p.ParseProgram()
		if len(p.Diagnostics()) == 0 {
			t.Errorf("accepted %s", source)
		}
	}
}

func TestImplMemberDiagnostics(t *testing.T) {
	for _, tc := range []struct{ source, at, message string }{
		{`impl Box { LIMIT = 42 }`, "LIMIT", "use 'const'"},
		{`impl Box { LIMIT: i64 = 42 }`, "LIMIT", "use 'const'"},
		{`impl Box: Reader { const LIMIT = 42 }`, "const", "only methods"},
		{`impl Box<i64> { const LIMIT = 42 }`, "const", "'impl Box' without type arguments"},
		{`impl<T> Box<T> { make(x:T) { x } }`, "make", "only instance methods"},
		{`impl Box<i64> { get(self: Box<i64>) { self.value } }`, "self", "unannotated self"},
		{`impl Box<i64> {}`, "Box", "requires an instance method"},
		{`impl<T> Box { get(self) { 42 } }`, "Box", "use receiver parameters"},
		{`impl Box { get(x, self) { x } }`, "self", "first parameter"},
		{`impl lib.Box<i64> { get(self) { 42 } }`, "Box", "local nominal"},
	} {
		p := New(lexer.New(tc.source))
		p.ParseProgram()
		d := p.Diagnostics()
		if len(d) == 0 || !strings.Contains(d[0].Message, tc.message) {
			t.Fatalf("%s: want %q, got %v", tc.source, tc.message, d)
		}
		checkSpanText(t, d[0].Span, tc.at)
	}
}
