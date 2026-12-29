package compiler

import (
	"monkey-go/src/ast"
	"monkey-go/src/bytecode"
)

// Direct calls only: capability-dependent values are not part of the
// context-independent BuiltinValue allowlist.
func (c *compiler) sessionBuiltinCall(n *ast.CallExpression, name string) {
	if len(n.Arguments) > bytecode.MaxStack {
		c.fail(n, "compiled builtin arity exceeds stack limit")
		return
	}
	if name == "args" {
		if len(n.Arguments) != 0 {
			c.fail(n, "invalid args arity")
			return
		}
		c.emit(bytecode.Arguments, 0, n.Span())
		return
	}
	for _, arg := range n.Arguments {
		c.expression(arg)
	}
	op, count, ok := sessionOperation(name, len(n.Arguments))
	if !ok {
		c.fail(n, "invalid %s arity", name)
		return
	}
	c.emitInvocation(n, op, count)
}

func sessionOperation(name string, count int) (bytecode.Opcode, uint32, bool) {
	switch name {
	case "readFile", "read_file":
		return bytecode.ReadFile, 0, count == 1
	case "writeFile", "write_file":
		return bytecode.WriteFile, 0, count == 2
	case "hostCallI64":
		return bytecode.HostCallI64, 0, count == 2
	case "fsReadBytes":
		return bytecode.ReadBytes, 0, count == 1
	case "fsWriteBytes":
		return bytecode.WriteBytes, 0, count == 2
	case "inputStream", "input_stream":
		return bytecode.InputStream, 0, count == 0
	case "input":
		return bytecode.Input, uint32(count), count <= 1
	default:
		return bytecode.Print, uint32(count), true
	}
}
