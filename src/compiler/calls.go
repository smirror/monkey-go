package compiler

import (
	"monkey-go/src/ast"
	"monkey-go/src/bytecode"
	"monkey-go/src/semantic"
)

// Dispatch on the normalized target. A stored callable field still follows
// the value path, even when its name matches an intrinsic or a method.
func (c *compiler) callValue(n *ast.CallExpression) {
	call := c.checked.Analysis.Calls[n]
	switch call.Kind {
	case semantic.MethodCall, semantic.ImportedMethodCall, semantic.ConstraintCall:
		c.methodCall(n, call)
		return
	case semantic.BindingCall:
		if c.directBuiltinCall(n, call.Binding) {
			return
		}
	case semantic.TypeMemberCall, semantic.IntrinsicCall:
		if c.builtinMember(n, call) {
			return
		}
	}
	c.callCheckedValue(n, call)
}

func (c *compiler) builtinMember(n *ast.CallExpression, call semantic.Call) bool {
	if call.Kind == semantic.TypeMemberCall && c.constructor(call.Field(), n.Arguments, n.Span()) {
		return true
	}
	return c.sequenceCall(n, call) || c.collectionMember(n, call)
}

func (c *compiler) directBuiltinCall(n *ast.CallExpression, id semantic.BindingID) bool {
	b := c.checked.Analysis.Bindings[id]
	if b.Kind != semantic.BuiltinBinding {
		return false
	}
	switch b.Symbol.Name {
	case "import":
		c.moduleImport(n)
	case "range":
		c.rangeCall(n)
	case "print", "args", "input", "inputStream", "readFile", "writeFile", "input_stream", "read_file", "write_file", "fsReadBytes", "fsWriteBytes", "hostCallI64":
		c.sessionBuiltinCall(n, b.Symbol.Name)
	default:
		return false
	}
	return true
}

func (c *compiler) callCheckedValue(n *ast.CallExpression, info semantic.Call) {
	typ := c.nodeType(n.Function)
	if !concreteCallable(typ) {
		c.fail(n, "compiled call requires a checked monomorphic callable")
		return
	}
	params := typ.Parameters()
	if len(params) != len(n.Arguments) {
		c.fail(n, "invalid compiled call arity")
		return
	}
	if len(info.Arguments) != len(params) {
		c.fail(n, "missing checked call arguments")
		return
	}
	// Keep the typed application site for template specialization.
	c.expression(n.Function)
	for i, arg := range n.Arguments {
		c.callArgument(arg, info.Arguments[i], params[i].ByName)
		if c.failure != nil {
			return
		}
	}
	c.emitNamedCall(n, len(params), callName(info.Callee))
}

func (c *compiler) callArgument(arg ast.Expression, info semantic.Argument, byName bool) {
	if info.Mode == semantic.UnresolvedMode || (info.Mode == semantic.ByName) != byName {
		c.fail(arg, "invalid checked argument mode")
		return
	}
	if info.Mode == semantic.Eager {
		c.expression(arg)
		return
	}
	f := c.checked.Analysis.Frames[info.Frame]
	if f == nil {
		c.fail(arg, "missing delayed argument frame")
		return
	}
	if f.Kind != semantic.DeferredFrame && f.Kind != semantic.CandidateFrame {
		c.fail(arg, "missing delayed argument frame")
		return
	}
	c.queueFunction(queuedFunction{node: arg, frame: info.Frame, expr: arg}, nil, "")
}

func callName(callee ast.Expression) string {
	if identifier, ok := callee.(*ast.Identifier); ok {
		return identifier.Value
	}
	return "<anonymous>"
}

// The diagnostic name belongs to the call instruction, not to the code
// that evaluated the receiver, resolved a witness or built a thunk.
func (c *compiler) emitNamedCall(n *ast.CallExpression, arity int, name string) {
	pc := c.emitInvocation(n, bytecode.CallValue, uint32(arity))
	if c.program.CallNames == nil {
		c.program.CallNames = make(map[int]string)
	}
	c.program.CallNames[pc] = name
}
