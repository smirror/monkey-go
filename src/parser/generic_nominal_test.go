package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"testing"
)

func TestGenericNominalSyntax(t *testing.T) {
	p := parseLocatedProgram(t, "struct Pair<A,B>{first:A,second:B}; enum Choice<T>{Empty,Value(T)}; Pair<i64,String>{first:1,second:\"x\"}; Choice<i64>.Value(1); match x{Choice<i64>.Value(v)=>v,Choice<i64>.Empty=>0}; method Pair<i64,String>.get(self){self.first}; impl Pair<i64,String>: Reader {read(self){self.first}}")
	s := p.Statements[0].(*ast.StructStatement)
	e := p.Statements[1].(*ast.EnumStatement)
	if len(e.TypeParameters) != 1 {
		t.Fatal("enum type parameter lost")
	}
	if len(s.TypeParameters) != 2 || s.TypeParameters[1].String() != "B" {
		t.Fatal("struct type parameters lost")
	}
	record := p.Statements[2].(*ast.ExpressionStatement).Expression.(*ast.RecordLiteral)
	if record.Type.String() != "Pair<i64, String>" {
		t.Fatal(record.Type.String())
	}
	call := p.Statements[3].(*ast.ExpressionStatement).Expression.(*ast.CallExpression)
	field := call.Function.(*ast.FieldExpression)
	name, args := ast.MemberTypeQualifier(field)
	if name == nil || name.Value != "Choice" || len(args) != 1 || args[0].String() != "i64" {
		t.Fatal("missing qualified type candidate")
	}
	m := p.Statements[4].(*ast.ExpressionStatement).Expression.(*ast.MatchExpression)
	if m.Arms[0].Pattern.EnumType.String() != "Choice<i64>" {
		t.Fatal("pattern type arguments lost")
	}
	if p.Statements[5].(*ast.MethodStatement).Receiver.String() != "Pair<i64, String>" ||
		p.Statements[6].(*ast.ImplStatement).Receiver.String() != "Pair<i64, String>" {
		t.Fatal("method receiver type arguments lost")
	}
	copy := ast.Modify(s, func(n ast.Node) ast.Node { return n }).(*ast.StructStatement)
	if copy.TypeParameters[0] == s.TypeParameters[0] {
		t.Fatal("generic declaration copy shares parameter node")
	}
	for _, source := range []string{"items[i].len()", "items[m[i,j]].len()", "items[i,j].len()"} {
		p = parseLocatedProgram(t, source)
		call = p.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.CallExpression)
		index := call.Function.(*ast.FieldExpression).Left.(*ast.IndexExpression)
		if index.Index == nil {
			t.Fatalf("value subscript alternative lost: %s", source)
		}
	}
}

func TestMalformedGenericNominalSyntax(t *testing.T) {
	for _, source := range []string{
		"struct Box<>{value:i64}", "struct Box<T,T>{value:T}", "Box<>{value:1}", "Box<i64,,>{value:1}",
		"match x{E<i64>=>1}", "method Box<i64>.get(self)", "impl Box<i64>: {}",
	} {
		p := New(lexer.New(source))
		p.ParseProgram()
		if len(p.Diagnostics()) == 0 {
			t.Fatalf("accepted %q", source)
		}
	}
}
