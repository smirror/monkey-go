package typecheck_test

import (
	"monkey-go/src/ast"
	"monkey-go/src/engine"
	"monkey-go/src/typecheck"
	"testing"
)

func TestPropagationLoweringOnlyMarksExecutableCopy(t *testing.T) {
	checked := engine.AnalyzeTypes("p.mk", "let f=fn(x:Option<i64>)->Option<i64>{some(x?)};")
	if len(checked.Diagnostics) != 0 {
		t.Fatal(checked.Diagnostics)
	}
	program, err := typecheck.LowerInterpreter(checked)
	if err != nil {
		t.Fatal(err)
	}
	find := func(program *ast.Program) *ast.PropagateExpression {
		fn := program.Statements[0].(*ast.LetStatement).Value.(*ast.FunctionLiteral)
		call := fn.Body.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.CallExpression)
		return call.Arguments[0].(*ast.PropagateExpression)
	}
	original := find(checked.Analysis.Program)
	lowered := find(program)
	if original.Checked {
		t.Fatal("source AST modified")
	}
	if !lowered.Checked {
		t.Fatal("executable propagation not marked")
	}
	if lowered.Span() != original.Span() {
		t.Fatal("lost source span")
	}
}
