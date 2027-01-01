package engine

import (
	"monkey-go/src/ast"
	"monkey-go/src/evaluator"
	"monkey-go/src/object"
	"monkey-go/src/semantic"
	"monkey-go/src/token"
	"monkey-go/src/typecheck"
	"sync"
)

// TypeSession is a persistent analysis-only session. It has no runtime
// environment or program I/O capabilities. A separate module-source grant
// may be supplied for static dependencies. Calls must be serialized.
type TypeSession struct {
	state   *typecheck.State
	macros  *object.Environment
	modules *moduleGraph
}

func NewTypeSession() *TypeSession {
	return NewTypeSessionWithModules(ModuleOptions{})
}

// NewTypeSessionWithModules grants only source reads, not program I/O.
func NewTypeSessionWithModules(options ModuleOptions) *TypeSession {
	return &TypeSession{
		modules: newModuleGraph(options),
		state:   newTypeState(),
		macros:  object.NewEnvironment(),
	}
}

// Analyze parses, expands and checks a submission without executing user
// expressions. Macro registration and lexical/type state commit together
// only after successful analysis. Capture shares existing macro cells but
// new macro definitions always declare fresh cells in a copy-on-write map.
func (s *TypeSession) Analyze(filename, source string) *typecheck.Result {
	return s.analyzeTraced(token.Source{Name: filename, Text: source}, nil)
}

// analyzeTraced reports exclusive phase transitions for this submission only.
func (s *TypeSession) analyzeTraced(source token.Source, trace func(phase, name string)) *typecheck.Result {
	if s.state == nil {
		*s = *NewTypeSession()
	}
	staged := s.modules.stage()
	if trace != nil {
		staged.trace = &analysisTrace{entry: source.Name, emit: trace}
	}
	deps := staged.dependencies(modulePath(staged.options.Entry))
	result, macros := analyzeSubmissionTraced(source, s.state, s.macros, deps, staged.trace)
	staged.trace = nil
	if result.Next != nil && len(result.Diagnostics) == 0 {
		s.state = result.Next
		s.macros = macros
		s.modules = staged
	}
	return result
}

// AnalyzeTypes is an opt-in static analysis entry point for one submission.
// Unlike Check it resolves names and checks types; neither API executes code.
func AnalyzeTypes(filename, source string) *typecheck.Result {
	return NewTypeSession().Analyze(filename, source)
}

// Checks copy the immutable prelude before adding session declarations.
var newTypeState = sync.OnceValue(func() *typecheck.State {
	return typecheck.NewState(semantic.Options{Builtins: evaluator.BuiltinNames()})
})

// Analyze a tentative source submission using the same boundary for
// analysis-only clients and checked execution. Neither the lexical nor
// macro snapshot is installed here; its caller owns the commit policy.
func analyzeSubmissionWithImports(filename, source string, state *typecheck.State, macros *object.Environment, dependencies typecheck.ModuleDependencies) (*typecheck.Result, *object.Environment) {
	return analyzeSubmissionTraced(token.Source{Name: filename, Text: source}, state, macros, dependencies, nil)
}

func analyzeSubmissionTraced(source token.Source, state *typecheck.State, macros *object.Environment, dependencies typecheck.ModuleDependencies, t *analysisTrace) (*typecheck.Result, *object.Environment) {
	staged := macros.Capture()
	t.phase("parse", source.Name)
	program, holes, diagnostics := prepare(source, staged, true)
	if len(diagnostics) != 0 {
		return &typecheck.Result{Diagnostics: diagnostics}, staged
	}
	t.phase("check", source.Name)
	checked := typecheck.CheckWithDependencies(program, state, dependencies)
	rejectUnreportedHoles(checked, holes)
	return checked, staged
}

// Fork stages analysis and macro changes without changing the original
// session. Analyze replaces the immutable snapshots on success.
func (s *TypeSession) Fork() *TypeSession {
	copy := *s
	return &copy
}

// ReconcileExecuted applies the same runtime-root binding contract used by
// the interpreter after partial execution. This is for execution backends
// without module initialization; analysis-only clients do not call it.
func (s *TypeSession) ReconcileExecuted(visible map[ast.Symbol]uint64) error {
	next, err := s.state.WithExecutedBindings(visible)
	if err != nil {
		return err
	}
	s.state = next
	return nil
}
