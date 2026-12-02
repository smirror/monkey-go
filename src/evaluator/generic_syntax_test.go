package evaluator

import (
	"monkey-go/src/ast"
	"monkey-go/src/object"
	"testing"
)

func TestMacroCopiesGenericTypeNames(t *testing.T) {
	env := object.NewEnvironment()
	expanded := expandMacroProgram(t, "let make = macro(T) { fn[T](x: T) -> T { x } }; make(1)", env)
	call := expanded.(*ast.Program).Statements[0].(*ast.ExpressionStatement).Expression.(*ast.MacroExpansion)
	fn := call.Body.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.FunctionLiteral)
	assertGenericTypeNames(t, fn)
	macro, _ := env.Get("make")
	template := macro.(*object.Macro).Body.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.FunctionLiteral)
	if fn.TypeParameters[0] == template.TypeParameters[0] {
		t.Fatal("generic parameter was not copied")
	}
	if fn.TypeParameters[0].Span().Source == nil {
		t.Fatal("generic parameter lost source location")
	}
}

func TestUncheckedGenericFunctionRejected(t *testing.T) {
	checkOperatorError(t, "fn[T](x) { x }", "type annotations require static checking (not yet implemented)")
}

func assertGenericTypeNames(t *testing.T, fn *ast.FunctionLiteral) {
	t.Helper()
	if len(fn.TypeParameters) != 1 {
		t.Fatal("missing generic type parameter")
	}
	for _, node := range []*ast.TypeExpression{fn.TypeParameters[0], fn.Parameters[0].Annotation, fn.ReturnType} {
		if node.String() != "T" {
			t.Fatalf("macro substituted type name: %s", node)
		}
	}
}
