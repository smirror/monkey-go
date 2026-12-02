package evaluator

import (
	"math"
	"monkey-go/src/ast"
	"monkey-go/src/object"
	"testing"
)

func TestScalarPatternEvaluation(t *testing.T) {
	for _, source := range []string{
		"match true { true => 42, false => 0 }",
		"match false { true => 0, false => 42 }",
		"match () { () => 42 }",
		"match 1.0 { 1 => 42, _ => 0 }",
		"match -1 { -1.0 => 42, _ => 0 }",
		"match 9007199254740993 { 9007199254740992.0 => 0, _ => 42 }",
		"match \"x\" { \"a\" => 0, \"x\" => 42 }",
		"match some(false) { Some(true) => 0, Some(false) => 42, None => 0 }",
		"match 1 { true => 0, _ => 42 }",
	} {
		t.Run(source, func(t *testing.T) { testIntegerObject(t, evalOperatorInput(t, source), 42) })
	}
}

func TestLiteralPatternPropagatesInvalidHostFloat(t *testing.T) {
	pattern := &ast.Pattern{Kind: ast.LiteralPattern, Literal: &ast.IntegerLiteral{Value: 1}}
	matched, failure := matchValue(pattern, &object.Float{Value: math.Inf(1)}, object.NewEnvironment())
	if matched {
		t.Fatal("nonfinite host value matched")
	}
	if _, ok := failure.(*object.Error); !ok {
		t.Fatal("equality diagnostic was swallowed")
	}
}

func TestMacroLiteralPatternsRemainSyntax(t *testing.T) {
	source := "let m = macro(x) { match x { Some(1) => 42, Some(_) => 0, None => 0 } }; m(some(1))"
	program := expandMacroProgram(t, source, object.NewEnvironment())
	testIntegerObject(t, Eval(program, object.NewEnvironment()), 42)
}
