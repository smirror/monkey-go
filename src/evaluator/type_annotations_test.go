package evaluator

import (
	"monkey-go/src/ast"
	"monkey-go/src/object"
	"testing"
)

func TestUncheckedInterpreterRejectsTypeAnnotations(t *testing.T) {
	for _, source := range []string{"let x: i64 = missing", "fn(x: i64) { x }", "let f = fn() -> i64 { 1 }"} {
		t.Run(source, func(t *testing.T) {
			err := runtimeError(t, evalNamed(t, "types.mk", source, object.NewEnvironment()))
			if err.Message != "type annotations require static checking (not yet implemented)" {
				t.Fatal(err.Message)
			}
			if err.Span.Source.Name != "types.mk" {
				t.Fatal("annotation diagnostic lost source")
			}
		})
	}
}

func TestAnnotatedMacroBindersPreserveSyntax(t *testing.T) {
	source := "let make = macro(name: ident, i64) { fn(lazy mut name: i64) -> Array[i64] { [name] } }; make(x, 99)"
	program := expandMacroProgram(t, source, object.NewEnvironment()).(*ast.Program)
	expansion := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.MacroExpansion)
	fn := expansion.Body.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.FunctionLiteral)
	if fn.Parameters[0].ParameterString() != "lazy mut x: i64" {
		t.Fatal(fn.Parameters[0].ParameterString())
	}
	if fn.ReturnType.String() != "Array[i64]" {
		t.Fatal(fn.ReturnType.String())
	}
	if fn.ReturnType.Span().Source == nil {
		t.Fatal("annotation lost original source")
	}
	err := runtimeError(t, Eval(program, object.NewEnvironment()))
	if err.Message != "type annotations require static checking (not yet implemented)" {
		t.Fatal(err.Message)
	}
}
