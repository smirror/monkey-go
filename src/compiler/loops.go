package compiler

import (
	"monkey-go/src/ast"
	"monkey-go/src/bytecode"
	"monkey-go/src/semantic"
	"monkey-go/src/token"
	"monkey-go/src/types"
)

type compiledLoop struct {
	marker     uint32
	start      uint32
	breaks     []int
	deferDepth int
}

func (c *compiler) allocateSlot(name *ast.Identifier) (uint32, bool) {
	id := c.checked.Analysis.Declarations[name]
	binding := c.checked.Analysis.Bindings[id]
	frame := c.checked.Analysis.Frames[binding.Frame]
	if !c.validSlotBinding(id, binding, frame) {
		c.fail(name, "only root bindings and root-frame loop locals are supported")
		return 0, false
	}
	if c.program.Slots >= bytecode.MaxSlots {
		c.fail(name, "global slot limit exceeded")
		return 0, false
	}
	slot := c.program.Slots
	c.program.Slots++
	c.slots[id] = slot
	return slot, true
}

func (c *compiler) beginLoop(node ast.Statement, iter ast.Expression) *compiledLoop {
	id := c.checked.Analysis.Loops[node].ID
	if id == 0 || c.nextLoop >= bytecode.MaxSlots {
		c.fail(node, "missing loop identity or loop marker limit exceeded")
		return nil
	}
	if c.loops == nil {
		c.loops = make(map[semantic.LoopID]*compiledLoop)
	}
	marker := c.nextLoop
	c.nextLoop++
	op := bytecode.LoopEnter
	if iter != nil {
		c.expression(iter)
		op = bytecode.ForEnter
	}
	c.emit(op, marker, node.Span())
	loop := &compiledLoop{marker: marker, start: uint32(len(c.instructions)), deferDepth: c.deferDepth}
	c.loops[id] = loop
	return loop
}

func (c *compiler) endLoop(node ast.Statement, loop *compiledLoop, exit int) {
	c.emit(bytecode.Pop, 0, node.Span())
	c.emit(bytecode.JumpBack, loop.start, node.Span())
	c.patch(exit)
	for _, jump := range loop.breaks {
		c.patch(jump)
	}
	c.emit(bytecode.LoopLeave, loop.marker, node.Span())
	c.constant(bytecode.Literal{Kind: types.Unit}, node.Span())
	delete(c.loops, c.checked.Analysis.Loops[node].ID)
}

func (c *compiler) whileLoop(node *ast.WhileStatement) {
	loop := c.beginLoop(node, nil)
	if loop == nil {
		return
	}
	c.expression(node.Condition)
	if node.Pattern != nil {
		c.patternTest(node.Pattern)
	}
	exit := c.emit(bytecode.JumpFalse, 0, node.Condition.Span())
	c.block(node.Body)
	c.endLoop(node, loop, exit)
}

func (c *compiler) forLoop(node *ast.ForInStatement) {
	kind := c.nodeType(node.Iterable).Kind()
	if !compiledIterable(kind) {
		c.fail(node, "compiled for-in requires Array, Range or Iterator")
		return
	}
	loop := c.beginLoop(node, node.Iterable)
	if loop == nil {
		return
	}
	slot, ok := c.iterationSlot(node)
	if !ok {
		return
	}
	c.emit(bytecode.ForNext, slot, iterationSpan(node))
	exit := c.emit(bytecode.JumpFalse, 0, node.Span())
	if node.Pattern != nil {
		c.emit(bytecode.Load, slot, node.Pattern.Span())
		c.destructurePattern(node.Pattern)
		c.emit(bytecode.Pop, 0, node.Pattern.Span())
	}
	c.block(node.Body)
	c.endLoop(node, loop, exit)
}

func (c *compiler) loopTransfer(node ast.Statement, again bool) {
	loop := c.loops[c.checked.Analysis.Controls[node]]
	if loop == nil {
		c.fail(node, "unavailable compiled loop target")
		return
	}
	for depth := c.deferDepth; depth > loop.deferDepth; depth-- {
		c.emit(bytecode.OpDeferLeave, 0, node.Span())
	}
	c.emit(bytecode.LoopReset, loop.marker, node.Span())
	if again {
		c.emit(bytecode.JumpBack, loop.start, node.Span())
		return
	}
	loop.breaks = append(loop.breaks, c.emit(bytecode.Jump, 0, node.Span()))
}

func (c *compiler) rangeCall(node *ast.CallExpression) {
	name, ok := node.Function.(*ast.Identifier)
	if !ok {
		c.fail(node, "unsupported compiled call")
		return
	}
	binding := c.checked.Analysis.Bindings[c.checked.Analysis.References[name].Binding]
	if binding.Kind != semantic.BuiltinBinding || binding.Symbol.Name != "range" || len(node.Arguments) < 1 || len(node.Arguments) > 3 {
		c.fail(node, "unsupported compiled call")
		return
	}
	for _, arg := range node.Arguments {
		c.expression(arg)
	}
	c.emit(bytecode.Range, uint32(len(node.Arguments)), node.Span())
}

func iterationSpan(node *ast.ForInStatement) token.Span {
	if node.Pattern != nil {
		return node.Pattern.Span()
	}
	return node.Variable.Span()
}

func compiledIterable(kind types.Kind) bool {
	switch kind {
	case types.Array, types.Range, types.Iterator:
		return true
	default:
		return false
	}
}

func (c *compiler) validSlotBinding(id semantic.BindingID, binding semantic.Binding, frame *semantic.Frame) bool {
	if id == 0 || frame == nil {
		return false
	}
	if !compiledBindingKind(binding.Kind) {
		return false
	}
	if c.frame == 0 {
		return frame.Kind == semantic.RootFrame
	}
	return binding.Frame == c.frame
}

func compiledBindingKind(kind semantic.BindingKind) bool {
	switch kind {
	case semantic.GlobalBinding, semantic.LocalBinding, semantic.IterationBinding, semantic.ParameterBinding, semantic.PatternBinding, semantic.ModuleBinding:
		return true
	default:
		return false
	}
}
