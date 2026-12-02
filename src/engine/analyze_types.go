package engine

import (
	"monkey-go/src/ast"
	"monkey-go/src/evaluator"
	"monkey-go/src/object"
	"monkey-go/src/semantic"
	"monkey-go/src/typecheck"
)

// TypeSession is a persistent analysis-only session. It has no runtime
// environment or I/O capabilities. Calls must be serialized by its owner.
type TypeSession struct {
	state  *typecheck.State
	macros *object.Environment
}

func NewTypeSession() *TypeSession {
	return &TypeSession{
		state:  newTypeState(),
		macros: object.NewEnvironment(),
	}
}

// Analyze parses, expands and checks a submission without executing user
// expressions. Macro registration and lexical/type state commit together
// only after successful analysis. Capture shares existing macro cells but
// new macro definitions always declare fresh cells in a copy-on-write map.
func (s *TypeSession) Analyze(filename, source string) *typecheck.Result {
	if s.state == nil {
		*s = *NewTypeSession()
	}
	result, macros := analyzeSubmission(filename, source, s.state, s.macros)
	if result.Next != nil && len(result.Diagnostics) == 0 {
		s.state = result.Next
		s.macros = macros
	}
	return result
}

// AnalyzeTypes is an opt-in static analysis entry point for one submission.
// Unlike Check it resolves names and checks types; neither API executes code.
func AnalyzeTypes(filename, source string) *typecheck.Result {
	return NewTypeSession().Analyze(filename, source)
}

func newTypeState() *typecheck.State {
	return typecheck.NewState(semantic.Options{Builtins: evaluator.BuiltinNames()})
}

// Analyze a tentative source submission using the same boundary for
// analysis-only clients and checked execution. Neither the lexical nor
// macro snapshot is installed here; its caller owns the commit policy.
func analyzeSubmission(filename, source string, state *typecheck.State, macros *object.Environment) (*typecheck.Result, *object.Environment) {
	staged := macros.Capture()
	program, diagnostics := prepare(filename, source, staged)
	if len(diagnostics) != 0 {
		return &typecheck.Result{Diagnostics: diagnostics}, staged
	}
	return typecheck.Check(program.(*ast.Program), state), staged
}
