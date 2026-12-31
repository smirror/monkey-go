// Package vmedit rebuilds and runs snapshots, never appending REPL state.
package vmedit

import (
	"hash/maphash"
	"monkey-go/src/bytecode"
	"monkey-go/src/compiler"
	"monkey-go/src/diagnostic"
	"monkey-go/src/engine"
	"monkey-go/src/internal/editguard"
	"monkey-go/src/token"
	"monkey-go/src/typecheck"
	"monkey-go/src/vm"
	"slices"
)

type EditRequest = engine.EditRequest

// EditSession retains at most one successful revision. Use its zero value
// and serialize Run calls. Dropping the session releases the caches.
type EditSession struct {
	checker  engine.EditChecker
	code     compiler.EditCache
	program  *bytecode.Program
	checksum uint64
}

// EditResult exposes the language's printed value, not a mutable VM object.
type EditResult struct {
	Type, Value string
	Diagnostics []diagnostic.Diagnostic
	Stats       EditStats
}

// Compiled and ReusedCode count initializer regions and the entry. Partial
// hits still lower queued function bodies. Bytes count retained source text
// and encoded instructions, not the total live heap.
type EditStats struct {
	engine.EditWork
	Compiled, ReusedCode         []string
	CompiledBodies, ReusedBodies int
	SourceBytes, CodeBytes       int
}

// Run stages both caches. Even a runtime failure leaves the last successful
// revision usable. Every invocation creates fresh globals and initializers.
func (s *EditSession) Run(req EditRequest) EditResult {
	next := *s
	analysis := next.checker.Check(req)
	stats := EditStats{EditWork: analysis.Work}
	result := next.execute(req.Entry, analysis, &stats)
	if len(result.Diagnostics) == 0 {
		*s = next
	}
	stats.SourceBytes = s.checker.SourceBytes()
	if s.program != nil {
		stats.CodeBytes = len(s.program.Code) + s.code.RetainedBytes()
	}
	result.Stats = stats
	return result
}

func (s *EditSession) execute(entry string, a engine.EditAnalysis, stats *EditStats) EditResult {
	if len(a.Diagnostics) != 0 {
		return editFailure(a.Diagnostics)
	}
	order := compileOrder(entry, a.Modules)
	if a.Identical && s.intact(a) {
		stats.ReusedCode = order
		stats.ReusedBodies = len(s.program.Functions)
	} else if reports := s.compile(a, order, stats); len(reports) != 0 {
		return editFailure(reports)
	}
	result := vm.Run(s.program)
	if len(result.Diagnostics) != 0 {
		return editFailure(result.Diagnostics)
	}
	if !a.Cacheable {
		*s = EditSession{}
	}
	return observedValue(a.Root, result)
}

func compileOrder(entry string, modules []engine.CheckedModuleSnapshot) []string {
	order := make([]string, 0, len(modules)+1)
	for _, m := range modules {
		order = append(order, m.Layout.ModulePath())
	}
	return append(order, entry)
}

func observedValue(root *typecheck.Result, result vm.Result) EditResult {
	out := EditResult{Type: typecheck.Display(root.Type)}
	// Empty submissions halt without pushing a value.
	if result.Value != nil {
		out.Value = result.Value.Inspect()
	}
	return out
}

var pairingSeed = maphash.MakeSeed()

// An intact executable must also belong to the current checked project.
// A body-only edit can retain the root and every namespace identity, so
// bind the image to all checked module results, not just module layouts.
func (s *EditSession) fingerprint(a engine.EditAnalysis) uint64 {
	var h maphash.Hash
	h.SetSeed(pairingSeed)
	maphash.WriteComparable(&h, a.Root)
	editguard.Values(&h, a.Modules)
	maphash.WriteComparable(&h, editguard.Program(s.program))
	return h.Sum64()
}

func (s *EditSession) intact(a engine.EditAnalysis) bool {
	return s.program != nil && s.program.Version == bytecode.Version && s.fingerprint(a) == s.checksum && s.program.Validate() == nil
}

func (s *EditSession) compile(a engine.EditAnalysis, order []string, stats *EditStats) []diagnostic.Diagnostic {
	if a.Work.Fallback != "" || a.Identical {
		s.code.Reset()
	}
	if a.Identical {
		stats.Fallback = "damaged bytecode"
	}
	program, hits, reports := s.code.Compile(a.Root, a.Modules)
	if len(reports) != 0 {
		return reports
	}
	stats.CompiledBodies = len(program.Functions)
	stats.Compiled = order[hits:]
	stats.ReusedCode = order[:hits:hits]
	s.program = program
	s.checksum = s.fingerprint(a)
	return nil
}

func editFailure(reports []diagnostic.Diagnostic) EditResult {
	out := slices.Clone(reports)
	for i := range out {
		d := &out[i]
		d.Span = copySpan(d.Span)
		d.Stack = slices.Clone(d.Stack)
		for j := range d.Stack {
			d.Stack[j].Span = copySpan(d.Stack[j].Span)
		}
	}
	return EditResult{Diagnostics: out}
}

func copySpan(s token.Span) token.Span {
	if s.Source != nil {
		copy := *s.Source
		s.Source = &copy
	}
	return s
}
