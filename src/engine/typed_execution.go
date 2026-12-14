package engine

import (
	"monkey-go/src/ast"
	"monkey-go/src/diagnostic"
	"monkey-go/src/evaluator"
	"monkey-go/src/object"
	"monkey-go/src/typecheck"
	"monkey-go/src/types"
)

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
	staged := s.modules.checked.stage()
	checked, macros := analyzeSubmissionWithImports(filename,source,s.typedState,s.macroEnv,staged.dependencies(modulePath(staged.options.Entry)))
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
	s.modules.checked=staged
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
	s.typedState = next.WithInitializedModules(s.modules.initializedNamespaces())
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
