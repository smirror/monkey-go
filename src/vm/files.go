package vm

import (
	"monkey-go/src/builtin"
	"monkey-go/src/bytecode"
	"monkey-go/src/object"
)

func (m *machine) hostOrModuleOperation(inst bytecode.Instruction) *object.Error {
	switch inst.Op {
	case bytecode.HostCallI64:
		return m.callSessionBuiltin(2, builtin.CallI64(m.host))
	case bytecode.ReadFile:
		return m.callSessionBuiltin(1, builtin.ReadFile(m.files))
	case bytecode.WriteFile:
		return m.callSessionBuiltin(2, builtin.WriteFile(m.files))
	case bytecode.ReadBytes:
		return m.callSessionBuiltin(1, builtin.ReadBytes(m.files))
	case bytecode.WriteBytes:
		return m.callSessionBuiltin(2, builtin.WriteBytes(m.files))
	default:
		return m.moduleOperation(inst)
	}
}

func (m *machine) callSessionBuiltin(arity uint32, fn object.BuiltinFunction) *object.Error {
	args, failure := m.take(arity)
	if failure != nil {
		return failure
	}
	return m.push(fn(args...))
}
