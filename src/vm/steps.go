package vm

import (
	"monkey-go/src/builtin"
	"monkey-go/src/bytecode"
	"monkey-go/src/diagnostic"
	"monkey-go/src/evaluator"
	"monkey-go/src/object"
	"monkey-go/src/token"
	"monkey-go/src/types"
	"slices"
)

func (m *machine) step(inst bytecode.Instruction, span token.Span) *object.Error {
	switch inst.Op {
	case bytecode.Constant:
		return m.loadConstant(inst.Arg)
	case bytecode.Pop:
		_, failure := m.take(1)
		return failure
	case bytecode.OpDeferEnter, bytecode.OpDeferLeave, bytecode.OpDefer:
		return m.deferStep(inst.Op)
	case bytecode.Call:
		return m.call(inst.Arg)
	case bytecode.MakeClosure:
		return m.makeClosure(inst.Arg)
	case bytecode.BuiltinValue:
		name, ok := bytecode.BuiltinName(inst.Arg)
		if !ok {
			return invalid("unknown compiled builtin")
		}
		fn, ok := evaluator.LookupValueBuiltin(name)
		if !ok {
			return invalid("compiled builtin unavailable")
		}
		return m.push(fn)
	case bytecode.Print:
		return m.printValues(inst.Arg)
	case bytecode.Arguments:
		return m.push(m.arguments.Fn())
	case bytecode.BindOwner, bytecode.ResolveGeneric, bytecode.MakeTemplate, bytecode.Specialize:
		return m.genericStep(inst)
	case bytecode.CallValue:
		return m.callValue(inst.Arg)
	case bytecode.Reserve:
		m.globals[inst.Arg] = &bindingCell{}
		return nil
	case bytecode.Bind:
		if len(m.stack) == 0 {
			return invalid("stack underflow: bind requires a value")
		}
		m.globals[inst.Arg] = m.stack[len(m.stack)-1]
		return nil
	case bytecode.Convert:
		values, err := m.take(1)
		if err != nil {
			return err
		}
		return m.push(builtin.ConvertScalar(m.program.TypeTargets[inst.Arg], values[0]))
	case bytecode.Load:
		return m.load(inst.Arg)
	case bytecode.Store:
		return m.store(inst.Arg)
	case bytecode.Jump, bytecode.JumpBack:
		m.pc = int(inst.Arg)
		return nil
	case bytecode.JumpFalse, bytecode.JumpTrue:
		return m.branch(inst)
	default:
		return m.operation(inst, span)
	}
}

func (m *machine) printValues(count uint32) *object.Error {
	values, failure := m.take(count)
	if failure != nil {
		return failure
	}
	if m.stdout == nil && len(values) != 0 {
		return &object.Error{Kind: diagnostic.IO, Message: "VM output is not granted"}
	}
	return m.push(evaluator.PrintValues(m.stdout, values))
}

func (m *machine) load(slot uint32) *object.Error {
	value := m.globals[slot]
	if cell, ok := value.(*bindingCell); ok {
		value = cell.value
	}
	if value == nil {
		return invalid("uninitialized global slot")
	}
	if thunk, ok := value.(*deferredClosure); ok {
		return m.enterClosure(thunk.closure, nil, false)
	}
	if ready, ok := value.(*evaluatedArgument); ok {
		return m.push(ready.value)
	}
	return m.push(value)
}

func (m *machine) store(slot uint32) *object.Error {
	if len(m.stack) == 0 {
		return invalid("stack underflow: store requires a value")
	}
	value := m.stack[len(m.stack)-1]
	if cell, ok := m.globals[slot].(*bindingCell); ok {
		cell.value = value
	} else {
		m.globals[slot] = value
	}
	return nil
}

func (m *machine) branch(inst bytecode.Instruction) *object.Error {
	values, failure := m.take(1)
	if failure != nil {
		return failure
	}
	condition, ok := values[0].(*object.Boolean)
	if !ok {
		return invalid("conditional jump requires Bool")
	}
	if condition.Value == (inst.Op == bytecode.JumpTrue) {
		m.pc = int(inst.Arg)
	}
	return nil
}

func (m *machine) operation(inst bytecode.Instruction, span token.Span) *object.Error {
	switch inst.Op {
	case bytecode.Binary, bytecode.Index:
		return m.binary(inst, span)
	case bytecode.Negate, bytecode.Not, bytecode.Complement:
		return m.unary(inst.Op, span)
	case bytecode.LoopEnter:
		return m.enterLoop(inst.Arg, nil)
	case bytecode.ForEnter:
		return m.enterFor(inst.Arg)
	case bytecode.ForNext:
		return m.nextFor(inst.Arg)
	case bytecode.LoopReset, bytecode.LoopLeave:
		return m.resetLoop(inst.Arg, inst.Op == bytecode.LoopLeave)
	case bytecode.Range:
		values, failure := m.take(inst.Arg)
		if failure != nil {
			return failure
		}
		return m.push(builtin.Range(values...))
	default:
		return m.collectionOperation(inst)
	}
}

func (m *machine) collectionOperation(inst bytecode.Instruction) *object.Error {
	switch inst.Op {
	case bytecode.Sequence:
		return m.sequenceCall(inst.Arg)
	case bytecode.CollectionMember:
		return m.collectionMember(inst.Arg)
	case bytecode.Destructure:
		return m.destructure(inst.Arg)
	case bytecode.CheckHashKey:
		return m.checkHashKey()
	case bytecode.HashMap:
		return m.hashMap(inst.Arg)
	case bytecode.Matrix:
		return m.matrix(inst.Arg)
	case bytecode.Array, bytecode.Tuple:
		return m.sequence(inst)
	default:
		return m.coordinateOperation(inst)
	}
}

func (m *machine) recordUpdateOperation(inst bytecode.Instruction) *object.Error {
	switch inst.Op {
	case bytecode.RecordCapture:
		return m.captureRecordPath(inst.Arg)
	case bytecode.RecordCommit:
		return m.commitRecordPath(inst.Arg)
	case bytecode.RecordNew, bytecode.RecordField:
		return m.recordOperation(inst)
	default:
		return m.mixedUpdateOperation(inst)
	}
}

func (m *machine) loadConstant(index uint32) *object.Error {
	literal := &m.program.Constants[index]
	if literal.Kind == types.Integer && literal.Descriptor == nil {
		if handled, failure := m.integerOperand(literal.Integer); handled {
			return failure
		}
	}
	value, err := literal.Value()
	if err != nil {
		return invalid(err.Error())
	}
	return m.push(value)
}

// Consume Constant + Binary without boxing a temporary i64. Preserve the
// original push limit and attribute failures (including macro frames) to Binary.
func (m *machine) integerOperand(right int64) (bool, *object.Error) {
	n := len(m.stack)
	if n == 0 || n >= bytecode.MaxStack {
		return false, nil
	}
	left, ok := m.stack[n-1].(*object.Integer)
	if !ok {
		return false, nil
	}
	next, err := bytecode.Decode(m.program.Code, m.pc)
	if err != nil || next.Op != bytecode.Binary {
		return false, nil
	}
	op, _ := bytecode.BinarySymbol(next.Arg)
	if token.IsBitwise(op) {
		return false, nil
	}
	m.pc++
	value := evaluator.ApplyIntegerBinary(op, left.Value, right)
	if failure, ok := value.(*object.Error); ok {
		return true, located(failure, m.program.Spans[m.pc-1])
	}
	m.stack[n-1] = value
	return true, nil
}

func (m *machine) binary(inst bytecode.Instruction, span token.Span) *object.Error {
	values, failure := m.take(2)
	if failure != nil {
		return failure
	}
	if inst.Op == bytecode.Index {
		return m.push(builtin.Index(values[0], values[1]))
	}
	operator, _ := bytecode.BinarySymbol(inst.Arg)
	return m.push(evaluator.ApplyBinary(operator, values[0], values[1], span))
}

func (m *machine) unary(op bytecode.Opcode, span token.Span) *object.Error {
	values, failure := m.take(1)
	if failure != nil {
		return failure
	}
	if op == bytecode.Complement {
		return m.push(evaluator.ApplyUnary("~", values[0], span))
	}
	if op == bytecode.Not {
		if _, ok := values[0].(*object.Boolean); !ok {
			return invalid("logical negation requires Bool")
		}
		return m.push(evaluator.ApplyUnary("!", values[0], span))
	}
	return m.push(evaluator.ApplyUnary("-", values[0], span))
}

func (m *machine) matrix(arg uint32) *object.Error {
	rows, cols := bytecode.MatrixShape(arg)
	values, failure := m.take(rows * cols)
	if failure != nil {
		return failure
	}
	matrix, ok := object.NewMatrix(int(rows), int(cols), values)
	if !ok {
		return invalid("matrix requires ordinary non-null elements")
	}
	return m.push(matrix)
}

func (m *machine) sequence(inst bytecode.Instruction) *object.Error {
	values, failure := m.take(inst.Arg)
	if failure != nil {
		return failure
	}
	// take returns a view into the operand stack, which subsequent pushes reuse.
	elements := slices.Clone(values)
	if inst.Op == bytecode.Tuple {
		return m.push(&object.Tuple{Elements: elements})
	}
	return m.push(&object.Array{Elements: elements})
}

func (m *machine) nominalOperation(inst bytecode.Instruction) *object.Error {
	if inst.Op == bytecode.NumericParser {
		return m.push(builtin.NumericParser(m.program.TypeTargets[inst.Arg]))
	}
	if inst.Op == bytecode.LoadRootMethod {
		return m.loadRootMethod(inst.Arg)
	}
	if inst.Op == bytecode.InputStream {
		return m.push(builtin.InputStream(m.stdin)())
	}
	if inst.Op == bytecode.Input {
		return m.readInput(inst.Arg)
	}
	return m.hostOrModuleOperation(inst)
}

func (m *machine) readInput(count uint32) *object.Error {
	args, failure := m.take(count)
	if failure != nil {
		return failure
	}
	if m.input == nil {
		return invalid("missing VM input adapter")
	}
	return m.push(m.input(args...))
}
