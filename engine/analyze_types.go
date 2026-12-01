package engine

import (
	"monkey-go/ast"
	"monkey-go/evaluator"
	"monkey-go/object"
	"monkey-go/semantic"
	"monkey-go/typecheck"
)

// AnalyzeTypes is an opt-in static analysis entry point for one submission.
// Unlike Check it resolves names and checks types; neither API executes code.
// Typed interpreter/CLI integration and persistent macro state are #259.
func AnalyzeTypes(filename, source string) *typecheck.Result {
	program, diagnostics := prepare(filename, source, object.NewEnvironment())
	if len(diagnostics) != 0 {
		return &typecheck.Result{Diagnostics: diagnostics}
	}
	state := typecheck.NewState(semantic.Options{Builtins: evaluator.BuiltinNames()})
	return typecheck.Check(program.(*ast.Program), state)
}
