package compiler

import (
	"hash/crc32"
	"maps"
	"monkey-go/src/bytecode"
	"monkey-go/src/diagnostic"
	"monkey-go/src/typecheck"
	"monkey-go/src/types"
	"slices"
)

// EditCache reuses a dependency-first module prefix across independent builds.
// Its zero value is ready for use. The owner must reset on environment changes
// and supply immutable checked snapshots. It is not safe for concurrent use.
type EditCache struct{ saved *editCheckpoint }

// Reset drops all retained module state.
func (s *EditCache) Reset() { s.saved = nil }

// RetainedBytes counts only the saved encoded module instructions, excluding
// plan tables, compiler metadata, checked snapshots and returned programs.
func (s *EditCache) RetainedBytes() int {
	if s.saved == nil {
		return 0
	}
	return len(s.saved.program.Code)
}

// Compile always lowers the entry and all queued bodies anew. The count is
// the number of module initializers skipped, not including the entry. The
// returned program is an immutable image for a fresh VM, not a REPL extension.
func (s *EditCache) Compile(checked *typecheck.Result, sources []ModuleSource) (*bytecode.Program, int, []diagnostic.Diagnostic) {
	if !acceptedAnalysis(checked) {
		p, reports := Compile(checked)
		return p, 0, reports
	}
	c := new(Session).nextCompiler(checked)
	marks := s.saved.restore(c, sources)
	reused := len(marks)
	marks = c.extendPrefix(marks, sources[reused:])
	if c.failure != nil {
		return nil, reused, []diagnostic.Diagnostic{*c.failure}
	}
	if s.saved.unchanged(reused, len(marks)) {
		p, reports := c.compileSubmission()
		return p, reused, reports
	}
	next := c.checkpoint(marks)
	p, reports := c.compileSubmission()
	if len(reports) == 0 {
		next.seal(p.Code)
		s.saved = next
	}
	return p, reused, reports
}

func (e *editCheckpoint) unchanged(reused, total int) bool {
	return reused > 0 && reused == total && reused == len(e.marks)
}

// Entry witnesses are consulted before module witnesses. Generic linking can
// backpatch earlier templates, so stop before the first affected module.
func (c *compiler) extendPrefix(marks []editMark, sources []ModuleSource) []editMark {
	if len(c.witnesses) != 0 {
		c.compileModules(sources)
		return nil
	}
	for i, source := range sources {
		if !c.compilePrefixModule(sources[i:], len(marks)) {
			break
		}
		marks = append(marks, editMark{unit: c.modules[source.Layout.ID()], tables: tableLengths(c.program)})
	}
	return marks
}

func (c *compiler) compilePrefixModule(remaining []ModuleSource, marked int) bool {
	c.compileModules(remaining[:1])
	if c.failure != nil {
		return false
	}
	if len(c.program.Modules) == marked || !c.canCheckpoint() {
		c.compileModules(remaining[1:])
		return false
	}
	return true
}

func (c *compiler) canCheckpoint() bool {
	return len(c.program.Templates) == 0 && len(c.instances) == 0 && len(c.available) == 0 && len(c.demands) == 0
}

type editCheckpoint struct {
	program  bytecode.Program
	queued   []queuedFunction
	marks    []editMark
	checksum uint32
}

type editMark struct {
	unit   *compiledModule
	tables editTables
}

// Capture before entry lowering patches function regions. Module slot and
// export maps are frozen at module exit; queued bodies select the method and
// template maps again, so isolate those even on an unsuccessful build.
func (c *compiler) checkpoint(marks []editMark) *editCheckpoint {
	if len(marks) == 0 {
		return nil
	}
	p := marks[len(marks)-1].tables.prefix(c.program, len(marks))
	for i := range marks {
		marks[i].unit = copyEditUnit(marks[i].unit)
	}
	return &editCheckpoint{program: p, marks: marks, queued: slices.Clone(c.queued[:len(p.Functions)])}
}

func copyEditUnit(unit *compiledModule) *compiledModule {
	out := *unit
	out.methods = maps.Clone(unit.methods)
	out.templates = maps.Clone(unit.templates)
	return &out
}

func (e *editCheckpoint) seal(code []byte) {
	if e == nil {
		return
	}
	e.program.Code = slices.Clone(code[:len(e.program.Spans)*bytecode.InstructionWidth])
	e.checksum = crc32.ChecksumIEEE(e.program.Code)
}

// This is private in-process state, not a deserialization boundary. Check the
// version, shape and accidental changes to encoded instructions (even valid
// operand changes). Compiler-owned semantic metadata and immutable snapshots
// are trusted. Only the complete image, including the new entry, can Validate.
func (e *editCheckpoint) intact() bool {
	p := &e.program
	return p.Version == bytecode.Version && len(e.marks) > 0 && len(e.marks) == len(p.Modules) &&
		len(e.queued) == len(p.Functions) && len(p.Code) > 0 && len(p.Code) == len(p.Spans)*bytecode.InstructionWidth &&
		crc32.ChecksumIEEE(p.Code) == e.checksum
}

func (e *editCheckpoint) matched(sources []ModuleSource) int {
	n := min(len(sources), len(e.marks))
	for i, mark := range e.marks[:n] {
		if !mark.matches(sources[i], i) || !e.validPlan(i, sources[i]) {
			return i
		}
	}
	return n
}

func (m editMark) matches(source ModuleSource, index int) bool {
	return m.unit != nil && int(m.unit.index) == index && m.unit.source == source && acceptedAnalysis(source.Checked)
}

func (e *editCheckpoint) validPlan(i int, source ModuleSource) bool {
	plan := e.program.Modules[i]
	return plan.Layout == source.Layout && plan.Layout.IsModuleNamespace() && plan.Entry > 0 && plan.Entry < plan.End &&
		int(plan.End) <= len(e.program.Spans) && plan.FirstSlot <= plan.EndSlot && plan.EndSlot <= e.program.Slots
}

func (e *editCheckpoint) restore(c *compiler, sources []ModuleSource) []editMark {
	if e == nil || len(c.witnesses) != 0 {
		return nil
	}
	if !e.intact() {
		return nil
	}
	n := e.matched(sources)
	if n == 0 {
		return nil
	}
	tables := e.marks[n-1].tables
	if !tables.fit(e.program) {
		return nil
	}
	instructions := e.decode(int(e.program.Modules[n-1].End))
	if instructions == nil {
		return nil
	}
	c.instructions = instructions
	c.program = tables.prefix(e.program, n)
	c.queued = slices.Clone(e.queued[:len(c.program.Functions)])
	return c.restoreUnits(e.marks[:n])
}

func (c *compiler) restoreUnits(prefix []editMark) []editMark {
	c.modules = make(map[types.ID]*compiledModule, len(prefix))
	marks := slices.Clone(prefix)
	for i := range marks {
		unit := copyEditUnit(marks[i].unit)
		marks[i].unit = unit
		c.modules[unit.source.Layout.ID()] = unit
		c.addModuleWitnesses(unit.source)
	}
	return marks
}

func (e *editCheckpoint) decode(end int) []bytecode.Instruction {
	instructions := make([]bytecode.Instruction, end)
	for i := range instructions {
		inst, err := bytecode.Decode(e.program.Code, i)
		if err != nil {
			return nil
		}
		instructions[i] = inst
	}
	return instructions
}
