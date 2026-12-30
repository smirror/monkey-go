package vm

import (
	"bytes"
	"monkey-go/src/bytecode"
	"monkey-go/src/object"
	"reflect"
	"slices"
)

// Session reuses one machine and its root cells. Its program is an
// append-only validated image: closures and lazy iterator callbacks keep
// the same instruction indices and machine identity across submissions.
type Session struct{ machine *machine }

func NewSession(options Options) *Session {
	return &Session{machine: newMachine(options)}
}

// Append executes only the newly appended root region. False means the
// bytecode image was rejected before any runtime effects.
func (s *Session) Append(program *bytecode.Program) (Result, bool) {
	if err := program.Validate(); err != nil {
		return failureResult(invalid(err.Error())), false
	}
	m := s.machine
	if !extendsProgram(m.program, program) {
		return failureResult(invalid("VM session requires an append-only program image")), false
	}
	start := 0
	if m.program != nil {
		start = len(m.program.Code) / bytecode.InstructionWidth
	}
	m.globals = append(m.globals, make([]object.Object, int(program.Slots)-len(m.globals))...)
	m.program = program
	m.pc = start
	result := m.run()
	m.restoreRoot()
	return result, true
}

func (m *machine) restoreRoot() {
	if len(m.calls) != 0 {
		m.globals = m.calls[0].slots
	}
	m.discardIncompleteModules()
	m.calls = nil
	m.loops = nil
	m.stack = nil
}

// InitializedRootSlot excludes an uncompleted reserved recursive binding.
func (s *Session) InitializedRootSlot(slot uint32) bool {
	if uint64(slot) >= uint64(len(s.machine.globals)) {
		return false
	}
	value := s.machine.globals[slot]
	if cell, ok := value.(*bindingCell); ok {
		value = cell.value
	}
	return value != nil
}

func extendsProgram(old, next *bytecode.Program) bool {
	if old == nil {
		return true
	}
	if len(next.Code) <= len(old.Code) || next.Slots < old.Slots {
		return false
	}
	if !bytes.HasPrefix(next.Code, old.Code) {
		return false
	}
	return sameProgramTables(old, next) && sameCallNames(old, next) && extendsMacroSites(old, next)
}

func sameProgramTables(old, next *bytecode.Program) bool {
	checks := []bool{
		samePrefix(old.Constants, next.Constants), samePrefix(old.Spans, next.Spans),
		samePrefix(old.Functions, next.Functions), extendsTemplates(old.Templates, next.Templates),
		samePrefix(old.TypeTargets, next.TypeTargets), samePrefix(old.Patterns, next.Patterns),
		samePrefix(old.Records, next.Records), samePrefix(old.RecordPaths, next.RecordPaths),
		samePrefix(old.Enums, next.Enums), samePrefix(old.Matches, next.Matches),
		samePrefix(old.DynamicPacks, next.DynamicPacks), samePrefix(old.DynamicCalls, next.DynamicCalls),
		samePrefix(old.Modules, next.Modules),
	}
	return !slices.Contains(checks, false)
}

func samePrefix[T any](old, next []T) bool {
	if len(old) == 0 {
		return true
	}
	return len(next) >= len(old) && reflect.DeepEqual(old, next[:len(old)])
}

func extendsMacroSites(old, next *bytecode.Program) bool {
	if !samePrefix(old.MacroSites, next.MacroSites) {
		return false
	}
	n := len(old.MacroSites)
	return len(next.MacroSites) == n || next.MacroSites[n].Start >= len(old.Spans)
}

func sameCallNames(old, next *bytecode.Program) bool {
	for pc, name := range old.CallNames {
		if next.CallNames[pc] != name {
			return false
		}
	}
	limit := len(old.Code) / bytecode.InstructionWidth
	for pc, name := range next.CallNames {
		if pc < limit && old.CallNames[pc] != name {
			return false
		}
	}
	return true
}

// Later uses can add a specialization of an earlier closure. Existing
// dispatch entries and the template itself must stay byte-for-byte stable.
func extendsTemplates(old, next []bytecode.Template) bool {
	if len(next) < len(old) {
		return false
	}
	for i, a := range old {
		b := next[i]
		if !extendsInstances(a, b) {
			return false
		}
		a.Instances, b.Instances = nil, nil
		if !reflect.DeepEqual(a, b) {
			return false
		}
	}
	return true
}

func extendsInstances(old, next bytecode.Template) bool {
	for key, index := range old.Instances {
		if got, ok := next.Instances[key]; !ok || got != index {
			return false
		}
	}
	return true
}
