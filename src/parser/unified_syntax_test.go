package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"testing"
)

func TestUnifiedDeclarations(t *testing.T) {
	source := "interface Reader { read(self) -> i64, scale(self,n:i64) -> i64 };"
	program := parseLocatedProgram(t, source+" struct Box<T> { value:T }; enum Choice<T> { Empty,Value(T) }; impl Box<i64>: Reader { read(self){self.value} scale(self,n){self.value*n} }; macro twice(x){x+x}; fn compare<A: Reader,B: Reader>(a:A,b:B){a.read()==b.read()};")
	if len(program.Statements) != 6 {
		t.Fatalf("statement count: %d", len(program.Statements))
	}
	contract := program.Statements[0].(*ast.InterfaceStatement)
	checkSpanText(t, contract.Span(), source)
	if contract.Name.Literal != "Reader" || len(contract.Methods) != 2 ||
		contract.Methods[0].Signature.String() != "fn() -> i64" ||
		contract.Methods[1].Signature.String() != "fn(i64) -> i64" {
		t.Fatal("wrong interface signatures")
	}
	box := program.Statements[1].(*ast.StructStatement)
	choice := program.Statements[2].(*ast.EnumStatement)
	if len(box.TypeParameters) != 1 || len(choice.TypeParameters) != 1 {
		t.Fatal("generic type parameters lost")
	}
	impl := program.Statements[3].(*ast.ImplStatement)
	if len(impl.Methods) != 2 || impl.Methods[0].Name.Literal != "read" || impl.Methods[1].Name.Literal != "scale" {
		t.Fatal("impl methods lost")
	}
	macro := program.Statements[4].(*ast.LetStatement)
	if _, ok := macro.Value.(*ast.MacroLiteral); !ok || macro.Name.Value != "twice" {
		t.Fatal("named macro was not normalized")
	}
	fn := program.Statements[5].(*ast.LetStatement).Value.(*ast.FunctionLiteral)
	if len(fn.TypeParameters) != 2 || fn.TypeParameters[0].Token.Literal == fn.TypeParameters[1].Token.Literal {
		t.Fatal("named bounds are not independent")
	}
	for i, param := range fn.TypeParameters {
		if param.Constraint.String() != "Reader" || fn.Parameters[i].Annotation.Token.Literal != param.Token.Literal {
			t.Fatal("named bound lost")
		}
	}
}

func TestUnifiedControlAndTagPatterns(t *testing.T) {
	for _, source := range []string{
		"if true {1} else {2}", "if (true) && false {1} else {2}",
		"while (x) && y {break}", "if (x > 0) {x}",
	} {
		parseLocatedProgram(t, source)
	}
	p := parseLocatedProgram(t, "match x{Option.Some(v)=>v,Option.None=>0}")
	m := p.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.MatchExpression)
	if m.Arms[0].Pattern.Kind != ast.SomePattern || m.Arms[0].Pattern.String() != "Option.Some(v)" ||
		m.Arms[1].Pattern.Kind != ast.NonePattern || m.Arms[1].Pattern.String() != "Option.None" {
		t.Fatal("qualified tag patterns were not normalized")
	}
}

func TestUnifiedSyntaxRejections(t *testing.T) {
	for _, source := range []string{
		"type Box<T> = T", "interface Reader<T> {read(self)->i64}",
		"type R struct { value:i64 }", "type R enum { A }", "type R interface { read(self)->i64 }",
		"interface R {read()->i64}", "interface R {read(self,x)->i64}",
		"interface R {read(self,x: impl R)->i64}",
		"fn f(x:impl Reader){x}", "fn f<T>(x:T,r:impl Reader){x}", "let f:fn(impl Reader)->i64 = f", "fn(x:impl lib.Reader){x}",
		"impl N: R {read(self)}", "macro name(x,x){x}",
		"fn Number.read(self){self.value}",
		"interface R {method read()->i64}",
		"impl N: R {method read(self){1}}",
		"match x{Option.Ok(v)=>v}", "match x{Result.Some(v)=>v}",
		"match x{Option.Some()=>0}", "match x{Option<i64>.Some(v)=>v}",
	} {
		p := New(lexer.New(source))
		p.ParseProgram()
		if len(p.Diagnostics()) == 0 {
			t.Fatalf("accepted %q", source)
		}
	}
}

func TestQualifiedTypeSyntax(t *testing.T) {
	p := parseLocatedProgram(t, "let p:lib.Box<i64>=lib.Box<i64>{value:42}; type Alias lib.Point; method Point.read(self){self.value}; match x{lib.Choice<i64>.Value(v)=>v,lib.Choice<i64>.Empty=>0}")
	binder := p.Statements[0].(*ast.LetStatement)
	if binder.Name.Annotation.String() != "lib.Box<i64>" || binder.Value.(*ast.RecordLiteral).Type.String() != "lib.Box<i64>" {
		t.Fatal("qualified type or generic argument lost")
	}
	decl := p.Statements[1].(*ast.TypeStatement)
	if decl.Target.String() != "lib.Point" {
		t.Fatal(decl.Target)
	}
	method := p.Statements[2].(*ast.MethodStatement)
	if method.Receiver.String() != "Point" || method.Name.Literal != "read" {
		t.Fatal("method qualifier consumed its member")
	}
	m := p.Statements[3].(*ast.ExpressionStatement).Expression.(*ast.MatchExpression)
	if m.Arms[0].Pattern.String() != "lib.Choice<i64>.Value(v)" {
		t.Fatal(m.Arms[0].Pattern)
	}
}
