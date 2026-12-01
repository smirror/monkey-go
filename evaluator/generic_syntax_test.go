package evaluator

import (
	"monkey-go/ast"
	"monkey-go/lexer"
	"monkey-go/object"
	"monkey-go/parser"
	"testing"
)

func TestMacroCopiesGenericTypeNames(t *testing.T) {
	p := parser.New(lexer.New("let make = macro(T) { fn[T](x: T) -> T { x } }; make(1)"))
	program := p.ParseProgram()
	if len(p.Diagnostics()) != 0 {
		t.Fatal(p.Diagnostics())
	}
	env := object.NewEnvironment()
	DefineMacros(program, env)
	expanded, err := ExpandMacros(program, env)
	if err != nil {
		t.Fatal(err)
	}
	call := expanded.(*ast.Program).Statements[0].(*ast.ExpressionStatement).Expression.(*ast.MacroExpansion)
	fn := call.Body.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.FunctionLiteral)
	if len(fn.TypeParameters) != 1 || fn.TypeParameters[0].String() != "T" ||
		fn.Parameters[0].Annotation.String() != "T" || fn.ReturnType.String() != "T" {
		t.Fatal("macro substituted a type name")
	}
	macro, _ := env.Get("make")
	template := macro.(*object.Macro).Body.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.FunctionLiteral)
	if fn.TypeParameters[0] == template.TypeParameters[0] || fn.TypeParameters[0].Span().Source == nil {
		t.Fatal("generic declaration lost its independent source-located AST")
	}
}

func TestUncheckedGenericFunctionRejected(t *testing.T) {
	checkOperatorError(t, "fn[T](x) { x }", "type annotations require static checking (not yet implemented)")
}
