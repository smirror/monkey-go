package compiler

import (
	"maps"
	"monkey-go/src/ast"
	"monkey-go/src/bytecode"
	"monkey-go/src/semantic"
	"monkey-go/src/typecheck"
	"monkey-go/src/types"
	"slices"
)

type queuedFunction struct {
	checked      *typecheck.Result
	moduleID     types.ID
	node         ast.Node
	frame        semantic.FrameID
	params       []*ast.Identifier
	captures     []semantic.BindingID
	body         *ast.BlockStatement
	expr         ast.Expression
	substitution map[types.ID]*types.Type
}

func (c *compiler) functionValue(fn *ast.FunctionLiteral) {
	typ := c.nodeType(fn)
	if poly := c.checked.FunctionTemplate(fn); poly.Kind() == types.Quantified {
		c.declareGenericTemplate(fn, fn, 0)
		if typ.Kind() == types.Function {
			c.resolveGeneric(types.Substitute(poly, c.substitution), typ, fn)
		}
		return
	}
	if !concreteCallable(typ) || len(fn.TypeParameters) != 0 {
		c.fail(fn, "unsupported compiled expression: function requires a monomorphic signature")
		return
	}
	c.queueFunction(queuedFunction{node: fn, frame: c.checked.Analysis.Functions[fn], params: fn.Parameters, body: fn.Body}, typ, c.checked.FunctionDisplay(fn))
}

func concreteCallable(typ *types.Type) bool {
	return typ.Kind() == types.Function && types.Concrete(typ)
}

// Ordinary closures and generic instances use the same parameter layout.
// An all-eager function needs no mode table.
func byNameParameters(params []*ast.Identifier) []bool {
	var modes []bool
	for i, p := range params {
		if !p.ByName {
			continue
		}
		if modes == nil {
			modes = make([]bool, len(params))
		}
		modes[i] = true
	}
	return modes
}

func (c *compiler) queueFunction(q queuedFunction, signature *types.Type, display string) {
	frame := c.checked.Analysis.Frames[q.frame]
	if frame == nil || len(c.queued) >= bytecode.MaxSlots {
		c.fail(q.node, "invalid or excessive function frames")
		return
	}
	q.captures = slices.Sorted(maps.Keys(frame.Captures))
	q.substitution = c.substitution
	q.checked = c.checked
	q.moduleID = c.moduleID
	sources := make([]uint32, 0, len(q.captures))
	for _, id := range q.captures {
		slot, ok := c.slots[id]
		if !ok {
			c.fail(q.node, "captured binding is not available in parent frame")
			return
		}
		sources = append(sources, slot)
	}
	index := uint32(len(c.queued))
	c.queued = append(c.queued, q)
	c.program.Functions = append(c.program.Functions, bytecode.Function{
		Signature: signature, Display: display,
		Arity: uint32(len(q.params)), Captures: sources, ByName: byNameParameters(q.params), Thunk: q.expr != nil,
	})
	c.emit(bytecode.MakeClosure, index, q.node.Span())
}

// Queue bodies instead of embedding nested regions. All function regions
// are disjoint, and the root skips them while retaining its result.
func (c *compiler) compileQueued() {
	rootSlots, rootCount, rootLoops, rootNext := c.slots, c.program.Slots, c.loops, c.nextLoop
	rootChecked := c.checked
	rootMethods, rootTemplates := c.methodSlots, c.genericTemplates
	c.entrySlots = rootSlots
	c.entryMethods, c.entryTemplates = rootMethods, rootTemplates
	for i := c.queuedStart; i < len(c.queued) && c.failure == nil; i++ {
		q := c.queued[i]
		c.checked = q.checked
		c.selectQueuedModule(q.moduleID)
		c.substitution = q.substitution
		skip := c.emit(bytecode.Jump, 0, q.node.Span())
		c.program.Functions[i].Entry = uint32(len(c.instructions))
		c.frame = q.frame
		c.slots = make(map[semantic.BindingID]uint32)
		c.program.Slots = 0
		c.loops = nil
		c.nextLoop = 0
		c.compileQueuedBody(q)
		c.emit(bytecode.Return, 0, q.node.Span())
		c.program.Functions[i].End = uint32(len(c.instructions))
		c.program.Functions[i].Slots = c.program.Slots
		c.patch(skip)
	}
	c.substitution = nil
	c.checked = rootChecked
	c.moduleID = ""
	c.methodSlots, c.genericTemplates = rootMethods, rootTemplates
	c.entrySlots = nil
	c.entryMethods, c.entryTemplates = nil, nil
	c.frame = 0
	c.slots, c.program.Slots, c.loops, c.nextLoop = rootSlots, rootCount, rootLoops, rootNext
}
