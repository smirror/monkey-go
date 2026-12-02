package evaluator

import (
	"fmt"
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"monkey-go/src/object"
	"monkey-go/src/parser"
	"reflect"
	"testing"

	"pgregory.net/rapid"
)

// Keep the generated language finite and arithmetic comfortably within int64.
// The expected value is built with the source, independently of Monkey's AST.
type macroPropertyExpression struct {
	source string
	value  int64
}

func macroPropertyExpressions(depth int) *rapid.Generator[macroPropertyExpression] {
	return rapid.Custom(func(t *rapid.T) macroPropertyExpression {
		if depth == 0 || rapid.Bool().Draw(t, "leaf") {
			value := rapid.Int64Range(-100, 100).Draw(t, "value")
			return macroPropertyExpression{fmt.Sprintf("(%d)", value), value}
		}
		left := macroPropertyExpressions(depth-1).Draw(t, "left")
		right := macroPropertyExpressions(depth-1).Draw(t, "right")
		if rapid.Bool().Draw(t, "subtract") {
			return macroPropertyExpression{
				fmt.Sprintf("(%s - %s)", left.source, right.source), left.value - right.value,
			}
		}
		return macroPropertyExpression{
			fmt.Sprintf("(%s + %s)", left.source, right.source), left.value + right.value,
		}
	})
}

func TestMacroReuseProperty(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		parameter := rapid.SampledFrom([]string{"x", "value", "argument"}).Draw(t, "parameter")
		definition := fmt.Sprintf("let twice = macro(%s) { %s + %s; };", parameter, parameter, parameter)
		macros := object.NewEnvironment()
		DefineMacros(parseMacroProperty(t, definition), macros)
		stored, _ := macros.Get("twice")
		macro := stored.(*object.Macro)
		// Parse an independent snapshot: cloning through production AST helpers
		// could hide the same sharing bug that this property is meant to detect.
		expected := parseMacroProperty(t, definition).Statements[0].(*ast.LetStatement).Value.(*ast.MacroLiteral)
		first := macroPropertyExpressions(3).Draw(t, "first")
		second := macroPropertyExpressions(3).Draw(t, "second")
		for _, argument := range []macroPropertyExpression{first, second, first} {
			source := fmt.Sprintf("twice(%s);", argument.source)
			program := parseMacroProperty(t, source)
			original := parseMacroProperty(t, source)
			expanded, err := ExpandMacros(program, macros)
			if err != nil {
				t.Fatalf("expand %s: %v", source, err)
			}
			checkMacroPropertyValue(t, Eval(expanded, object.NewEnvironment()), 2*argument.value)

			invocation := expanded.(*ast.Program).Statements[0].(*ast.ExpressionStatement).Expression.(*ast.MacroExpansion)
			sum := invocation.Body.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.InfixExpression)
			// An edit to one expanded occurrence must not affect its sibling,
			// the caller's argument, or the reusable definition (including spans).
			mutateMacroPropertyInteger(sum.Left)
			checkMacroPropertyValue(t, Eval(sum.Right, object.NewEnvironment()), argument.value)
			if !reflect.DeepEqual(program, original) {
				t.Fatalf("expanding or editing %s changed its original AST", source)
			}
			if !reflect.DeepEqual(macro.Body, expected.Body) || !reflect.DeepEqual(macro.Parameters, expected.Parameters) {
				t.Fatalf("expanding or editing %s changed the reusable definition", source)
			}
		}
	})
}

func parseMacroProperty(t *rapid.T, source string) *ast.Program {
	p := parser.New(lexer.NewWithFilename("property.mk", source))
	program := p.ParseProgram()
	if errors := p.Errors(); len(errors) != 0 {
		t.Fatalf("generated invalid program %s: %v", source, errors)
	}
	return program
}

func checkMacroPropertyValue(t *rapid.T, got object.Object, want int64) {
	value, ok := got.(*object.Integer)
	if !ok || value.Value != want {
		t.Fatalf("want integer %d, got %T (%+v)", want, got, got)
	}
}

func mutateMacroPropertyInteger(expression ast.Expression) {
	switch expression := expression.(type) {
	case *ast.IntegerLiteral:
		expression.Value++
	case *ast.PrefixExpression:
		mutateMacroPropertyInteger(expression.Right)
	case *ast.InfixExpression:
		mutateMacroPropertyInteger(expression.Left)
	default:
		panic(fmt.Sprintf("unexpected generated expression %T", expression))
	}
}
