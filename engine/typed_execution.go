package engine

import (
	"monkey-go/ast"
	"monkey-go/diagnostic"
	"monkey-go/evaluator"
	"monkey-go/object"
	"monkey-go/semantic"
	"monkey-go/typecheck"
	"monkey-go/types"
)

func newTypeState() *typecheck.State {
	return typecheck.NewState(semantic.Options{Builtins: evaluator.BuiltinNames()})
}

// LookupType reports a checked, currently visible binding type. It never
// reports tentative declarations that evaluation did not install.
func (s *Session) LookupType(name string) (*types.Type, bool) {
	if s.typedState == nil || s.typedFailure != nil {
		return nil, false
	}
	return s.typedState.Lookup(name)
}

func (s *Session) executeTyped(filename, source string) Result {
	if s.typedFailure != nil {
		return typedBoundaryFailure(s.typedFailure)
	}
	macros := s.macroEnv.Capture()
	program, diagnostics := prepare(filename, source, macros)
	if len(diagnostics) != 0 {
		return Result{Diagnostics: diagnostics}
	}
	checked := typecheck.Check(program.(*ast.Program), s.typedState)
	if len(checked.Diagnostics) != 0 {
		return Result{Diagnostics: checked.Diagnostics}
	}
	executable, err := typecheck.LowerInterpreter(checked)
	if err != nil {
		return typedBoundaryFailure(err)
	}
	// No code, I/O or persistent macro registration happens before here.
	// Once evaluation starts, preserve existing partial-effect semantics.
	s.macroEnv = macros
	return s.executeChecked(executable, checked.Next)
}

func (s *Session) executeChecked(program *ast.Program, tentative *typecheck.State) Result {
	value := evaluator.Eval(program, s.env)
	next, err := tentative.WithExecutedBindings(s.env.ExecutedRootBindings())
	if err != nil {
		// Fail closed if an unexpected backend/analysis mismatch occurs.
		// Never reset or falsely roll back already executed runtime effects.
		s.typedFailure = err
		return typedBoundaryFailure(err)
	}
	s.typedState = next
	if failure, ok := value.(*object.Error); ok {
		return Result{Diagnostics: []diagnostic.Diagnostic{failure.Diagnostic()}}
	}
	return Result{Value: value}
}

func typedBoundaryFailure(err error) Result {
	return Result{Diagnostics: []diagnostic.Diagnostic{{
		Kind: typecheck.DiagnosticKind, Message: "typed execution boundary: " + err.Error(),
	}}}
}
