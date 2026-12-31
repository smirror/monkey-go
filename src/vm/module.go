package vm

import (
	"monkey-go/src/bytecode"
	"monkey-go/src/object"
	"monkey-go/src/types"
)

func (m *machine) moduleOperation(inst bytecode.Instruction) *object.Error {
	switch inst.Op {
	case bytecode.ModuleImport:
		return m.importModule(inst.Arg)
	case bytecode.ModuleFinish:
		return m.finishModule(inst.Arg)
	case bytecode.LoadRootValue:
		return m.loadRootValue(inst.Arg)
	default:
		return m.dynamicOperation(inst)
	}
}

func (m *machine) rootSlots() []object.Object {
	if len(m.calls) != 0 {
		return m.calls[0].slots
	}
	return m.globals
}

func (m *machine) loadRootValue(slot uint32) *object.Error {
	root := m.rootSlots()
	if uint64(slot) >= uint64(len(root)) {
		return invalid("root value slot out of bounds")
	}
	value := root[slot]
	if cell, ok := value.(*bindingCell); ok {
		value = cell.value
	}
	if value == nil {
		return invalid("root value is not initialized")
	}
	return m.push(value)
}

func (m *machine) importModule(index uint32) *object.Error {
	if cached := m.moduleCache[index]; cached != nil {
		return m.push(cached)
	}
	if m.loadingModules[index] {
		return invalid("cyclic module initialization")
	}
	if len(m.calls) >= bytecode.MaxCallDepth {
		return invalid("call stack overflow")
	}
	plan := m.program.Modules[index]
	if m.loadingModules == nil {
		m.loadingModules = make(map[uint32]bool)
	}
	m.loadingModules[index] = true
	root := m.rootSlots()
	frame := callFrame{pc: m.pc, slots: m.globals, stack: m.stack, loops: m.loops, module: index + 1, traced: true}
	m.calls = append(m.calls, frame)
	m.globals = root
	m.stack = nil
	m.loops = nil
	m.pc = int(plan.Entry)
	return nil
}

func (m *machine) finishModule(index uint32) *object.Error {
	if len(m.calls) == 0 || m.calls[len(m.calls)-1].module != index+1 {
		return invalid("module finish without matching initializer")
	}
	if len(m.stack) != 1 || len(m.loops) != 0 {
		return invalid("unbalanced module initializer")
	}
	value, err := moduleNamespace(m.program.Modules[index].Layout, m.stack[0])
	if err != nil {
		return err
	}
	if m.moduleCache == nil {
		m.moduleCache = make(map[uint32]*object.Record)
	}
	m.moduleCache[index] = value
	delete(m.loadingModules, index)
	m.stack[0] = value
	return m.returnFromCall()
}

func moduleNamespace(layout *types.Type, value object.Object) (*object.Record, *object.Error) {
	var fields []object.Object
	switch v := value.(type) {
	case *object.Tuple:
		fields = v.Elements
	case *object.Unit:
	default:
		return nil, invalid("invalid checked module exports")
	}
	namespace, ok := object.NewRecord(layout, fields)
	if !ok {
		return nil, invalid("invalid checked module namespace")
	}
	return namespace, nil
}

func (m *machine) discardIncompleteModules() {
	for index := range m.loadingModules {
		plan := m.program.Modules[index]
		clear(m.globals[plan.FirstSlot:plan.EndSlot])
	}
	m.loadingModules = nil
}

// InitializedModules exposes only successfully completed namespaces for
// the shared checked session's runtime reconciliation.
func (s *Session) InitializedModules() map[types.ID]bool {
	ready := make(map[types.ID]bool)
	for index := range s.machine.moduleCache {
		ready[s.machine.program.Modules[index].Layout.ID()] = true
	}
	return ready
}
