package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"testing"
)

func TestDestructureSyntax(t *testing.T) {
	for _, tc := range []struct{ source string; mutable bool; names int }{
		{"let (x,y) = (1,2);", false, 2},
		{"let mut ((x,),_,()) = ((1,),2,());", true, 1},
		{"let (x,): Tuple[i64] = (1,);", false, 1},
	} {
		t.Run(tc.source, func(t *testing.T) {
			p := parseLocatedProgram(t, tc.source)
			stmt := p.Statements[0].(*ast.DestructureStatement)
			if stmt.Mutable != tc.mutable {
				t.Fatal("incorrect mutability")
			}
			if len(stmt.Pattern.Binders()) != tc.names {
				t.Fatal("incorrect binders")
			}
			checkSpanText(t, stmt.Span(), tc.source)
		})
	}
}

func TestDestructureRejectsRefutableOrMalformedSyntax(t *testing.T) {
	for _, source := range []string{
		"let (x) = (1,)", "let () = ()", "let (x,x) = (1,2)",
		"let (Some(x),y) = (some(1),2)", "let (x,1) = (1,2)",
		"let (x,y): = (1,2)", "let (x,y)", "let (x,y) =",
	} {
		t.Run(source, func(t *testing.T) {
			p := New(lexer.New(source))
			p.ParseProgram()
			if len(p.Diagnostics()) == 0 {
				t.Fatal("invalid destructuring accepted")
			}
		})
	}
}
