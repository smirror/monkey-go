package semantic_test

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"testing"
)

func TestQuantifiedParameterCallModes(t *testing.T) {
	result := accepted(t, "let use = fn(f: fn[T](lazy T)->T) -> i64 { f[i64](42) };", nil)
	fn := functionAt(result, 0)
	call := fn.Body.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.CallExpression)
	if !result.TypeApplications[call.Function.(*ast.IndexExpression)] {
		t.Fatal("quantified parameter lost explicit type arguments")
	}
	if result.Calls[call].Arguments[0].Mode != semantic.ByName {
		t.Fatal("quantified annotation lost lazy mode")
	}
}

func TestAnnotatedCallableCellMode(t *testing.T) {
	result := accepted(t, "let mut f: (fn(lazy i64)->i64) = fn(lazy x: i64)->i64 { x }; f(42)", nil)
	call := expressionAt(result, 1).(*ast.CallExpression)
	if result.Calls[call].Arguments[0].Mode != semantic.ByName {
		t.Fatal("annotated mutable cell did not retain fixed callable mode")
	}
}
