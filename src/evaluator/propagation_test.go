package evaluator

import (
	"monkey-go/src/ast"
	"monkey-go/src/object"
	"testing"
)

func TestUncheckedPropagationRejectsBeforeOperand(t *testing.T) {
	checkOperatorError(t, "(1/0)?", "failure propagation requires static checking")
}

func TestCheckedPropagationRuntimeTags(t *testing.T) {
	env := object.NewEnvironment()
	for _, tc := range []struct {
		source string
		want   string
		exits  bool
	}{
		{"some(42)", "42", false}, {"ok(42)", "42", false}, {"none()", "None", true}, {"err(\"bad\")", "Err(bad)", true},
	} {
		t.Run(tc.source, func(t *testing.T) {
			p := expandMacroProgram(t, tc.source, object.NewEnvironment()).(*ast.Program)
			operand := p.Statements[0].(*ast.ExpressionStatement).Expression
			result := evalPropagation(&ast.PropagateExpression{Operand: operand, Checked: true}, env)
			returned, exits := result.(*object.ReturnValue)
			if exits != tc.exits {
				t.Fatal("wrong control result")
			}
			if exits {
				result = returned.Value
			}
			if result.Inspect() != tc.want {
				t.Fatal(result.Inspect())
			}
		})
	}
}

func TestCheckedPropagationRejectsHostMismatch(t *testing.T) {
	result := evalPropagation(&ast.PropagateExpression{Operand: &ast.IntegerLiteral{Value: 1}, Checked: true}, object.NewEnvironment())
	if _, ok := result.(*object.Error); !ok {
		t.Fatal("invalid runtime tag accepted")
	}
}
