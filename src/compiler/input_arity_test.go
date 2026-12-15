package compiler

import (
	"testing"

	"monkey-go/src/ast"
	"monkey-go/src/engine"
)

func TestCompileInputForms(t *testing.T) {
	checked := engine.AnalyzeTypes("input.mk", `(input(),input("prompt"))`)
	if _, reports := Compile(checked); len(reports) != 0 {
		t.Fatal(reports)
	}
	c := testCompiler(t, `input("prompt")`)
	stmt := c.checked.Analysis.Program.Statements[0].(*ast.ExpressionStatement)
	call := stmt.Expression.(*ast.CallExpression)
	call.Arguments = append(call.Arguments, call.Arguments[0])
	c.sessionBuiltinCall(call, "input")
	assertLoweringFailure(t, c, "invalid input arity")
}
