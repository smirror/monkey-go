package semantic_test

import (
	"monkey-go/src/ast"
	"testing"
)

func TestPropagationResolvesOperandInsideFunction(t *testing.T) {
	result := accepted(t, "let f=fn(x:Option<i64>)->Option<i64>{some(x?)};", nil)
	fn := functionAt(result, 0)
	call := fn.Body.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.CallExpression)
	p := call.Arguments[0].(*ast.PropagateExpression)
	if result.References[p.Operand.(*ast.Identifier)].Binding != result.Declarations[fn.Parameters[0]] {
		t.Fatal("operand not resolved")
	}
}

func TestPropagationRejectsNonFunctionAndThunkBoundaries(t *testing.T) {
	for _, source := range []string{
		"some(1)?",
		"let lazyCall=fn(lazy x:i64){x}; let f=fn()->Option<i64>{some(lazyCall(some(1)?))};",
	} {
		assertDiagnostic(t, source, "failure propagation requires a function boundary")
	}
	accepted(t, "let f=fn(g:fn(i64)->i64,x:Option<i64>)->Option<i64>{some(g(x?))};", nil)
	assertDiagnostic(t, "let f=fn(g,x:Option<i64>)->Option<i64>{some(g(x?))};", "failure propagation requires a function boundary")
}
