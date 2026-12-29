package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"testing"
)

func TestLetTypeAnnotation(t *testing.T) {
	for _, tc := range []struct {
		source, annotation, rendering string
	}{
		{"let x: i64 = 1", "i64", "i64"},
		{"let mut xs: Array<Option<i64>>=[]", "Array<Option<i64>>", "Array<Option<i64>>"},
		{"let x: i64|None = none()", "i64|None", "i64 | None"},
		{"let x: (fn(lazy i64)->String)|None = none()", "(fn(lazy i64)->String)|None", "(fn(lazy i64) -> String) | None"},
		{"let x: Unit = ()", "Unit", "Unit"},
		{"let x: Missing<Other> = 1", "Missing<Other>", "Missing<Other>"},
	} {
		t.Run(tc.source, func(t *testing.T) {
			program := parseLocatedProgram(t, tc.source)
			binder := program.Statements[0].(*ast.LetStatement).Name
			assertTypeSyntax(t, binder.Annotation, tc.annotation, tc.rendering)
		})
	}
}

func assertTypeSyntax(t *testing.T, node *ast.TypeExpression, source, rendering string) {
	t.Helper()
	if node == nil {
		t.Fatal("missing annotation")
	}
	checkSpanText(t, node.Span(), source)
	if node.String() != rendering {
		t.Fatalf("type rendering %q, want %q", node.String(), rendering)
	}
}

func TestFunctionAnnotations(t *testing.T) {
	source := "fn(lazy mut x: Array<i64>, y: fn()->Unit) -> i64 | None { x }"
	program := parseLocatedProgram(t, source)
	fn := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.FunctionLiteral)
	assertTypeSyntax(t, fn.Parameters[0].Annotation, "Array<i64>", "Array<i64>")
	assertTypeSyntax(t, fn.Parameters[1].Annotation, "fn()->Unit", "fn() -> Unit")
	assertTypeSyntax(t, fn.ReturnType, "i64 | None", "i64 | None")
	if fn.Parameters[0].ParameterString() != "lazy mut x: Array<i64>" {
		t.Fatal("parameter modifiers lost")
	}
}

func TestFunctionTypeReturnPrecedence(t *testing.T) {
	program := parseLocatedProgram(t, "let f: fn(lazy i64, Bool)->i64|None = 1")
	node := program.Statements[0].(*ast.LetStatement).Name.Annotation
	if node.Form != ast.FunctionType || node.Result.Form != ast.UnionType {
		t.Fatal("callable result must consume the union")
	}
	if !node.Parameters[0].ByName || node.Parameters[1].ByName {
		t.Fatal("incorrect evaluation mode")
	}
}

func TestTypeSyntaxRejectsMalformedAnnotations(t *testing.T) {
	for _, source := range []string{
		"let x: = 1", "let x: Array<> = 1", "let x: Array<i64,,> = 1",
		"let x: Array<i64 = 1", "let x: Array[i64] = 1", "let x: i64| = 1", "let x: fn(i64) = 1",
		"let x: (i64,, Bool) = 1", "fn(x:) {}", "fn() -> {}",
		"fn(x: i64,,) {}", "macro(x: i64) {}", "macro() -> i64 {}",
		"1 |", "1 -> 2",
	} {
		t.Run(source, func(t *testing.T) {
			p := New(lexer.New(source))
			p.ParseProgram()
			if len(p.Diagnostics()) == 0 {
				t.Fatalf("accepted malformed annotation: %s", source)
			}
		})
	}
}
