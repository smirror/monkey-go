package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"strings"
	"testing"
)

func TestBracketCallCandidates(t *testing.T) {
	for _, tc := range []struct {
		source string
		args   int
		value  bool
	}{
		{"f<i64>(1)", 1, false},
		{"lib.identity<i64>(1)", 1, false},
		{"lib.identity<lib.Box<i64>>(x)", 1, false},
		{"lib.identity<fn(i64)->i64>(f)", 1, false},
		{"record.items[i+1](2)", 0, true},
		{"f<Array<i64>>([])", 1, false},
		{"f<HashMap<String,i64>>({})", 1, false},
		{"f<i64,String>(1,\"x\")", 2, false},
		{"f<i64 | None>(1)", 1, false},
		{"f<fn(i64)->i64>(1)", 1, false},
		{"f<(i64)>(1)", 1, false},
		{"a[i + 1](2)", 0, true},
		{"a[0](2)", 0, true},
	} {
		t.Run(tc.source, func(t *testing.T) {
			program := parseLocatedProgram(t, tc.source)
			call := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.CallExpression)
			index := call.Function.(*ast.IndexExpression)
			if len(index.TypeArguments) != tc.args || (index.Index != nil) != tc.value {
				t.Fatalf("unexpected alternatives: %#v", index)
			}
			if tc.args != 0 && index.TypeArguments[0].Span().Source == nil {
				t.Fatal("missing type argument location")
			}
		})
	}
	program := parseLocatedProgram(t, "a[i]")
	index := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.IndexExpression)
	if len(index.TypeArguments) != 0 || index.Index == nil {
		t.Fatal("ordinary index acquired type arguments")
	}
}

func TestQualifiedEnumBracketCandidate(t *testing.T) {
	for _, source := range []string{"lib.Choice<u8>.Value(42)", "lib.Choice<u8>.Empty", "lib.Choice<lib.Box<i64>>.Empty"} {
		program := parseLocatedProgram(t, source)
		expr := program.Statements[0].(*ast.ExpressionStatement).Expression
		if call, ok := expr.(*ast.CallExpression); ok {
			expr = call.Function
		}
		field := expr.(*ast.FieldExpression)
		owner, typ := ast.ModuleTypeQualifier(field)
		if owner == nil || owner.Value != "lib" || typ.Token.Literal != "Choice" || len(typ.Arguments) != 1 {
			t.Fatalf("qualified candidate lost: %s", source)
		}
	}
}

func TestGenericMigration(t *testing.T) {
	for _, source := range []string{"fn id[T](x:T){x}", "struct Box[T]{x:T}", "let x:Array[i64]=[]", "method[T] Box[T].get(self){ self.x }", "impl[T] Box[T]:Reader {}"} {
		p := New(lexer.New(source))
		p.ParseProgram()
		if len(p.Errors()) == 0 || !strings.Contains(p.Errors()[0], "use <...>") {
			t.Errorf("%s: %v", source, p.Errors())
		}
	}
}

func TestComputedLookaheadKeepsListSeparators(t *testing.T) {
	for _, input := range []string{"[one()<x,y>(0)]", "pair(one()<x,y>(0))", "pair(a[0]<x, /* gap */ y>(0))"} {
		expr := parseLocatedProgram(t, input).Statements[0].(*ast.ExpressionStatement).Expression
		var items []ast.Expression
		switch node := expr.(type) {
		case *ast.ArrayLiteral:
			items = node.Elements
		case *ast.CallExpression:
			items = node.Arguments
		}
		if len(items) != 2 {
			t.Fatalf("%s: lost outer separator: %s", input, expr)
		}
		for i, op := range []string{"<", ">"} {
			if cmp, ok := items[i].(*ast.InfixExpression); !ok || cmp.Operator != op {
				t.Errorf("%s: expected comparison %s at %d", input, op, i)
			}
		}
	}
}

func TestComparisonAndGenericCall(t *testing.T) {
	for _, src := range []string{"f < a > (b)", "make() <T>(x)", "fs[0] < x", "make()<x", "fs[0]<x + 1", "a<b", "x>>1", "x>=y"} {
		expr := parseLocatedProgram(t, src).Statements[0].(*ast.ExpressionStatement).Expression
		if _, ok := expr.(*ast.InfixExpression); !ok {
			t.Fatalf("%s became %T", src, expr)
		}
	}
	for _, src := range []string{"fn id<T>(x:T)->T{x};id<i64>(42)", "let x:Array<Option<i64>>=[]", "let x:Option<i64>=none()", "let x:Array<Array<Option<i64>>>=[]"} {
		parseLocatedProgram(t, src)
	}
}
