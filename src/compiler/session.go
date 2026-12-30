package compiler

import (
	"maps"
	"monkey-go/src/ast"
	"monkey-go/src/bytecode"
	"monkey-go/src/diagnostic"
	"monkey-go/src/semantic"
	"monkey-go/src/typecheck"
	"slices"
)

// Session owns stable bytecode addresses across submissions. A value copy
// stages the next compilation; Compile installs only a successful snapshot.
type Session struct{ current *compiler }

func (s *Session) Compile(checked *typecheck.Result) (*bytecode.Program, []diagnostic.Diagnostic) {
	return s.CompileWithModules(checked, nil)
}

func (s *Session) CompileWithModules(checked *typecheck.Result, sources []ModuleSource) (*bytecode.Program, []diagnostic.Diagnostic) {
	if !acceptedAnalysis(checked) {
		return nil, []diagnostic.Diagnostic{{Kind: DiagnosticKind, Message: "compilation requires successful type analysis"}}
	}
	c := s.nextCompiler(checked)
	c.compileModules(sources)
	program, reports := c.compileSubmission()
	if len(reports) == 0 {
		s.current = c
	}
	return program, reports
}

func (s *Session) nextCompiler(checked *typecheck.Result) *compiler {
	if s.current == nil {
		return &compiler{checked: checked, slots: make(map[semantic.BindingID]uint32), program: bytecode.Program{Version: bytecode.Version}, witnesses: checked.Analysis.ConstraintWitnesses}
	}
	c := *s.current
	c.checked = checked
	c.instructions = slices.Clone(c.instructions)
	c.program = cloneProgram(c.program)
	c.slots = maps.Clone(c.slots)
	c.genericTemplates = maps.Clone(c.genericTemplates)
	c.instances = maps.Clone(c.instances)
	c.available = slices.Clone(c.available)
	c.demands = slices.Clone(c.demands)
	c.methodSlots = maps.Clone(c.methodSlots)
	c.queued = slices.Clone(c.queued)
	c.queuedStart = len(c.queued)
	c.witnesses = append(slices.Clone(c.witnesses), checked.Analysis.ConstraintWitnesses...)
	c.nextLoop = 0
	c.modules = maps.Clone(c.modules)
	c.moduleWitnesses = slices.Clone(c.moduleWitnesses)
	return &c
}

// ExecutedBindings selects the newest actually installed root binding for
// each hygienic symbol. Historical slots remain available to old closures.
func (s *Session) ExecutedBindings(initialized func(uint32) bool) map[ast.Symbol]uint64 {
	out := make(map[ast.Symbol]uint64)
	if s.current == nil {
		return out
	}
	c := s.current
	for id, slot := range c.slots {
		binding := c.checked.Analysis.Bindings[id]
		if !rootBinding(c.checked.Analysis, binding) || !initialized(slot) {
			continue
		}
		if uint64(id) > out[binding.Symbol] {
			out[binding.Symbol] = uint64(id)
		}
	}
	return out
}

func rootBinding(analysis *semantic.Analysis, binding semantic.Binding) bool {
	scope, ok := analysis.Scopes[binding.Scope]
	return ok && scope.Kind == semantic.RootScope
}

func cloneProgram(p bytecode.Program) bytecode.Program {
	p.Constants = slices.Clone(p.Constants)
	p.Spans = slices.Clone(p.Spans)
	p.CallNames = maps.Clone(p.CallNames)
	p.MacroSites = slices.Clone(p.MacroSites)
	p.Functions = slices.Clone(p.Functions)
	p.Templates = slices.Clone(p.Templates)
	for i := range p.Templates {
		p.Templates[i].Instances = maps.Clone(p.Templates[i].Instances)
	}
	p.TypeTargets = slices.Clone(p.TypeTargets)
	p.Patterns = slices.Clone(p.Patterns)
	p.Records = slices.Clone(p.Records)
	p.RecordPaths = slices.Clone(p.RecordPaths)
	p.Enums = slices.Clone(p.Enums)
	p.Matches = slices.Clone(p.Matches)
	p.DynamicPacks = slices.Clone(p.DynamicPacks)
	p.DynamicCalls = slices.Clone(p.DynamicCalls)
	p.Modules = slices.Clone(p.Modules)
	return p
}
