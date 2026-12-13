package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"testing"
)

func TestContextualTypeAliasGrammar(t *testing.T) {
	source := "alias Entry = Tuple[i64, String]; type(42);"
	p := parseLocatedProgram(t, source)
	decl := p.Statements[0].(*ast.TypeAliasStatement)
	if decl.Name.Literal != "Entry" {
		t.Fatal("missing type alias name")
	}
	assertTypeSyntax(t, decl.Target, "Tuple[i64, String]", "Tuple[i64, String]")
	checkSpanText(t, decl.Span(), "alias Entry = Tuple[i64, String];")
	call := p.Statements[1].(*ast.ExpressionStatement).Expression.(*ast.CallExpression)
	if call.Function.String() != "type" {
		t.Fatal("type builtin became reserved")
	}
}

func TestTypeAliasSyntaxErrors(t *testing.T) {
	for _, source := range []string{"alias Name", "type Name", "alias Name = ", "alias Name[] = T", "alias Name[T,T] = T", "type Name[T] = T"} {
		t.Run(source, func(t *testing.T) {
			p := New(lexer.New(source))
			p.ParseProgram()
			if len(p.Diagnostics()) == 0 {
				t.Fatal("accepted malformed type alias")
			}
		})
	}
}

func TestAliasRemainsContextual(t *testing.T) {
	p:=parseLocatedProgram(t,"let alias = fn(x){x}; alias(42); type(42); alias Id=i64; type Legacy=i64;")
	if len(p.Statements)!=5 {t.Fatal("missing statements")}
	for _,i:=range []int{3,4} {
		decl,ok:=p.Statements[i].(*ast.TypeAliasStatement)
		if !ok {t.Fatalf("statement %d is not an alias",i)}
		if decl.TokenLiteral()!=[]string{"alias","type"}[i-3] {t.Fatal("lost source spelling")}
	}
}
