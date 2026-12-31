package vm

import (
	"monkey-go/src/builtin"
	"monkey-go/src/bytecode"
	"monkey-go/src/diagnostic"
	"monkey-go/src/object"
	"monkey-go/src/sequence"
)

// State lives on the operand stack so a coordinate can itself call a
// function, enter a loop, or start another indexed operation.
type indexCursor struct {
	parent    object.Object
	remaining int
	tensor    *object.Tensor
	shape     []int
	coords    []int64
	update    *updateSnapshot
}

func (*indexCursor) Type() object.ObjectType { return "VM_INDEX" }
func (*indexCursor) Inspect() string         { return "<index>" }

func (m *machine) coordinateOperation(inst bytecode.Instruction) *object.Error {
	switch inst.Op {
	case bytecode.IndexStart, bytecode.UpdateDense:
		return m.startIndex(inst)
	case bytecode.IndexGuard:
		return m.guardIndex(inst.Arg)
	case bytecode.SliceGuard:
		return m.guardSlice(inst.Arg)
	case bytecode.IndexAdvance:
		return m.advanceIndex()
	default:
		return m.recordUpdateOperation(inst)
	}
}

func (m *machine) startIndex(inst bytecode.Instruction) *object.Error {
	args, failure := m.take(1)
	if failure != nil {
		return failure
	}
	c := &indexCursor{remaining: int(inst.Arg)}
	if inst.Op == bytecode.UpdateDense {
		path, err := m.take(1)
		if err != nil {
			return err
		}
		snapshot, ok := path[0].(*updateSnapshot)
		if !ok {
			return invalid("update snapshot missing")
		}
		c.update = snapshot
	}
	return m.push(c.enter(args[0]))
}

func (c *indexCursor) enter(value object.Object) object.Object {
	c.parent = value
	switch v := value.(type) {
	case *object.Matrix:
		c.tensor = v.ToTensor()
	case *object.Tensor:
		c.tensor = v
	default:
		if c.update != nil {
			return invalid("dense update requires Matrix or Tensor")
		}
		return c
	}
	c.shape = c.tensor.Shape()
	if len(c.shape) != c.remaining {
		return c.absent()
	}
	return c
}

func (c *indexCursor) absent() object.Object {
	if c.update == nil {
		return &object.Option{}
	}
	message := "tensor update index out of range or rank mismatch"
	if _, ok := c.parent.(*object.Matrix); ok {
		message = "matrix update index out of range"
	}
	return &object.Error{Kind: diagnostic.Runtime, Message: message}
}

// Leave the missing lookup on the stack and skip all endpoint code.
func (m *machine) guardSlice(target uint32) *object.Error {
	if len(m.stack) == 0 {
		return invalid("missing slice receiver")
	}
	if value, ok := m.stack[len(m.stack)-1].(*object.Option); ok {
		if _, present := value.Get(); !present {
			m.pc = int(target)
		}
	}
	return nil
}

func (m *machine) guardIndex(target uint32) *object.Error {
	if len(m.stack) == 0 {
		return invalid("missing coordinate state")
	}
	switch top := m.stack[len(m.stack)-1].(type) {
	case *indexCursor:
		return nil
	case *object.Option:
		if _, present := top.Get(); !present {
			m.pc = int(target)
			return nil
		}
	}
	return invalid("invalid coordinate state")
}

func (m *machine) advanceIndex() *object.Error {
	args, failure := m.take(2)
	if failure != nil {
		return failure
	}
	c, ok := args[0].(*indexCursor)
	if !ok || c.remaining <= 0 {
		return invalid("invalid coordinate state")
	}
	c.remaining--
	if c.tensor == nil {
		return m.push(c.lookup(args[1]))
	}
	return m.denseCoordinate(c, args[1])
}

func (c *indexCursor) lookup(key object.Object) object.Object {
	if c.remaining == 0 {
		return builtin.Index(c.parent, key)
	}
	found := builtin.Get(c.parent, key)
	opt, ok := found.(*object.Option)
	if !ok {
		return found
	}
	item, present := opt.Get()
	if !present {
		return opt
	}
	return c.enter(item)
}

func (m *machine) denseCoordinate(c *indexCursor, key object.Object) *object.Error {
	index, ok := key.(*object.Integer)
	if !ok {
		return invalid("dense coordinate requires i64")
	}
	pos, ok := sequence.Position(c.shape[len(c.coords)], index.Value)
	if !ok {
		return m.push(c.absent())
	}
	c.coords = append(c.coords, int64(pos))
	if c.remaining != 0 {
		return m.push(c)
	}
	value, ok := c.tensor.At(c.coords...)
	if !ok {
		return invalid("invalid dense coordinates")
	}
	if c.update == nil {
		return m.push(value)
	}
	snapshot := c.update
	c.update = nil
	return m.appendUpdate(snapshot, value, c.replace)
}

func (c *indexCursor) replace(value object.Object) object.Object {
	out, ok := c.tensor.With(value, c.coords...)
	if !ok {
		return invalid("invalid dense update value")
	}
	if _, matrix := c.parent.(*object.Matrix); matrix {
		m, _ := out.AsMatrix()
		return m
	}
	return out
}
