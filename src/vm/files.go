package vm

import (
	"monkey-go/src/builtin"
	"monkey-go/src/bytecode"
	"monkey-go/src/object"
)

func (m *machine) fileOrModuleOperation(inst bytecode.Instruction) *object.Error {
	switch inst.Op {
	case bytecode.ReadFile:
		return m.callFileBuiltin(1, builtin.ReadFile(m.files))
	case bytecode.WriteFile:
		return m.callFileBuiltin(2, builtin.WriteFile(m.files))
	case bytecode.ReadBytes:
		return m.callFileBuiltin(1, builtin.ReadBytes(m.files))
	case bytecode.WriteBytes:
		return m.callFileBuiltin(2, builtin.WriteBytes(m.files))
	default:
		return m.moduleOperation(inst)
	}
}

func (m *machine) callFileBuiltin(arity uint32, fn object.BuiltinFunction) *object.Error {
	args, failure := m.take(arity)
	if failure != nil {
		return failure
	}
	return m.push(fn(args...))
}
