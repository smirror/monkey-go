package vm

import "monkey-go/src/object"

// Constrained generic calls can refer to an implementation declared after
// the generic function. Only a checked root closure may be loaded here.
func (m *machine) loadRootMethod(slot uint32) *object.Error {
	root := m.globals
	if len(m.calls) != 0 {
		root = m.calls[0].slots
	}
	if uint64(slot) >= uint64(len(root)) {
		return invalid("root method slot out of bounds")
	}
	value := root[slot]
	if cell, ok := value.(*bindingCell); ok {
		value = cell.value
	}
	fn, ok := value.(*compiledClosure)
	if !ok {
		return invalid("root method is not initialized")
	}
	return m.push(fn)
}
