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
		state:  typecheck.NewState(semantic.Options{Builtins: evaluator.BuiltinNames()}),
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
	macros := s.macros.Capture()
	program, diagnostics := prepare(filename, source, macros)
	if len(diagnostics) != 0 {
		return &typecheck.Result{Diagnostics: diagnostics}
	}
	result := typecheck.Check(program.(*ast.Program), s.state)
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
