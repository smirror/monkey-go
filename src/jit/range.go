package jit

import (
	"monkey-go/src/bytecode"
	"monkey-go/src/types"
)

// A range fits in a pair of i64s. Keep its exclusive stop in the normal
// slot and only allocate a companion start for slots that can hold ranges.
// Allocas belong in the entry block, even when the constructor is in a loop.
func (e *emitter) rangeStarts(r *region) {
	stack := make([]bool, r.maxDepth)
	locals := make([]bool, len(e.inputs[r.entry].locals))
	for _, pc := range r.pcs {
		in := e.inputs[pc]
		markRanges(stack, in.stack)
		markRanges(locals, in.locals)
		inst := e.instructions[pc]
		if storesRange(in.stack, inst.Op) {
			locals[inst.Arg] = true
		}
	}
	e.allocateStarts("s", stack)
	e.allocateStarts("local", locals)
}

func markRanges(slots []bool, values []value) {
	for i, v := range values {
		if v.kind == types.Range {
			slots[i] = true
		}
	}
}

func storesRange(stack []value, op bytecode.Opcode) bool {
	if op != bytecode.Bind && op != bytecode.Store {
		return false
	}
	return stack[len(stack)-1].kind == types.Range
}

func (e *emitter) allocateStarts(prefix string, slots []bool) {
	for i, used := range slots {
		if used {
			e.line("  %%%sStart%d = alloca i64", prefix, i)
		}
	}
}

func (e *instruction) makeRange() {
	base := len(e.stack) - int(e.Arg)
	start := "0"
	if e.Arg == 2 {
		start = e.load(base, "start")
		e.store(base, e.load(base+1, "stop"))
	}
	e.line("  store i64 %s, ptr %%sStart%d", start, base)
	e.next()
}

func (e *instruction) bindStart(slot int) {
	if e.stack[slot].kind == types.Range {
		e.line("  %%bindingStart%d = load i64, ptr %%sStart%d", e.pc, slot)
		e.line("  store i64 %%bindingStart%d, ptr %%localStart%d", e.pc, e.Arg)
	}
}

func (e *instruction) loadStart(slot int) {
	if e.inputs[e.pc].locals[e.Arg].kind == types.Range {
		e.line("  %%readStart%d = load i64, ptr %%localStart%d", e.pc, e.Arg)
		e.line("  store i64 %%readStart%d, ptr %%sStart%d", e.pc, slot)
	}
}
