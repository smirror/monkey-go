package jit

import (
	"fmt"
	"monkey-go/src/bytecode"
	"monkey-go/src/types"
	"slices"
)

const maxInstructions = 2048

type value struct {
	kind     types.Kind
	function uint32
}

func scalar(kind types.Kind) value { return value{kind: kind} }

type state struct {
	region *region
	stack  []value
	locals []value
}

type region struct {
	entry, end int
	params     []value
	result     types.Kind
	maxDepth   int
}

type checkedCode struct {
	program      *bytecode.Program
	instructions []bytecode.Instruction
	inputs       []*state
	root         region
	functions    []region
}

func analyze(program *bytecode.Program) (*checkedCode, error) {
	if err := program.Validate(); err != nil {
		return nil, err
	}
	count := len(program.Code) / bytecode.InstructionWidth
	if count > maxInstructions || len(program.Templates) != 0 || len(program.Modules) != 0 {
		return nil, fmt.Errorf("JIT subset: no templates or modules; at most %d instructions", maxInstructions)
	}
	c := &checkedCode{program: program, instructions: make([]bytecode.Instruction, count), inputs: make([]*state, count), root: region{end: count}, functions: make([]region, len(program.Functions))}
	for pc := range count {
		inst, err := bytecode.Decode(program.Code, pc)
		if err != nil {
			return nil, err
		}
		if err = checkInstruction(program, inst); err != nil {
			return nil, fmt.Errorf("JIT subset at %d: %w", pc, err)
		}
		c.instructions[pc] = inst
	}
	if err := c.walk(&c.root, program.Slots); err != nil {
		return nil, err
	}
	return c, nil
}

func checkInstruction(p *bytecode.Program, inst bytecode.Instruction) error {
	switch inst.Op {
	case bytecode.Constant:
		l := p.Constants[inst.Arg]
		if l.Descriptor != nil || !scalarKind(l.Kind) {
			return fmt.Errorf("unsupported constant")
		}
	case bytecode.MakeClosure:
		fn := p.Functions[inst.Arg]
		if len(fn.Captures) != 0 || len(fn.ByName) != 0 || fn.Thunk {
			return fmt.Errorf("expected eager capture-free function")
		}
	case bytecode.Range:
		if inst.Arg != 1 {
			return fmt.Errorf("expected range(stop)")
		}
	case bytecode.Pop, bytecode.Binary, bytecode.Negate, bytecode.Not, bytecode.Jump, bytecode.JumpFalse, bytecode.JumpTrue, bytecode.Halt, bytecode.Return,
		bytecode.Reserve, bytecode.Bind, bytecode.Load, bytecode.Store, bytecode.CallValue, bytecode.JumpBack, bytecode.LoopEnter, bytecode.LoopLeave, bytecode.ForEnter, bytecode.ForNext:
	default:
		return fmt.Errorf("unsupported opcode %d", inst.Op)
	}
	return nil
}

func scalarKind(k types.Kind) bool {
	return k == types.Integer || k == types.Boolean || k == types.Unit
}

func (c *checkedCode) walk(r *region, slots uint32) error {
	initial := &state{region: r, locals: make([]value, slots)}
	copy(initial.locals, r.params)
	c.inputs[r.entry] = initial
	for pc := r.entry; pc < r.end; pc++ {
		in := c.inputs[pc]
		if in == nil || in.region != r {
			continue
		}
		inst := c.instructions[pc]
		s := state{stack: slices.Clone(in.stack), locals: slices.Clone(in.locals)}
		if err := c.transfer(&s, pc, inst); err != nil {
			return fmt.Errorf("JIT stack at %d: %w", pc, err)
		}
		r.maxDepth = max(r.maxDepth, len(s.stack))
		if inst.Op == bytecode.Return || inst.Op == bytecode.Halt {
			if err := r.exit(inst.Op, s.stack); err != nil {
				return err
			}
			continue
		}
		for _, target := range successors(pc, inst) {
			if err := c.join(r, pc, target, s); err != nil {
				return err
			}
		}
	}
	return nil
}

func (r *region) exit(op bytecode.Opcode, stack []value) error {
	n := len(stack)
	if op == bytecode.Halt && n > 1 {
		return fmt.Errorf("unbalanced halt")
	}
	if n == 0 {
		if op == bytecode.Return {
			return fmt.Errorf("return underflow")
		}
		if r.result != types.Invalid {
			return fmt.Errorf("inconsistent return")
		}
		return nil
	}
	kind := stack[n-1].kind
	if !scalarKind(kind) {
		return fmt.Errorf("unsupported return type")
	}
	if r.result != types.Invalid && r.result != kind {
		return fmt.Errorf("inconsistent return")
	}
	r.result = kind
	return nil
}

func successors(pc int, inst bytecode.Instruction) []int {
	switch inst.Op {
	case bytecode.Jump, bytecode.JumpBack:
		return []int{int(inst.Arg)}
	case bytecode.JumpTrue, bytecode.JumpFalse:
		return []int{pc + 1, int(inst.Arg)}
	default:
		return []int{pc + 1}
	}
}

// A back edge must preserve every known slot and the entire operand stack.
// Forward joins retain only definitely initialized, identical local types.
func (c *checkedCode) join(r *region, pc, target int, s state) error {
	if target < r.entry || target >= r.end {
		return fmt.Errorf("JIT invalid successor at %d", pc)
	}
	old := c.inputs[target]
	if old != nil && old.region != r {
		return fmt.Errorf("JIT crosses function boundary")
	}
	if old == nil {
		if target <= pc {
			return fmt.Errorf("JIT missing loop header")
		}
		c.inputs[target] = &state{region: r, stack: s.stack, locals: slices.Clone(s.locals)}
		return nil
	}
	if !slices.Equal(old.stack, s.stack) {
		return fmt.Errorf("JIT incompatible stack join at %d", target)
	}
	for i, v := range old.locals {
		if v.kind == types.Invalid || v == s.locals[i] {
			continue
		}
		if target <= pc {
			return fmt.Errorf("JIT loop changes local type at %d", target)
		}
		old.locals[i] = value{}
	}
	return nil
}

func (c *checkedCode) transfer(s *state, pc int, inst bytecode.Instruction) error {
	n := len(s.stack)
	var v value
	switch inst.Op {
	case bytecode.Constant:
		v = scalar(c.program.Constants[inst.Arg].Kind)
	case bytecode.Load:
		v = s.locals[inst.Arg]
		if v.kind == types.Invalid {
			return fmt.Errorf("uninitialized slot")
		}
	case bytecode.Bind, bytecode.Store:
		if n == 0 {
			return fmt.Errorf("store underflow")
		}
		s.locals[inst.Arg] = s.stack[n-1]
		return nil
	case bytecode.Reserve:
		s.locals[inst.Arg] = value{}
		return nil
	case bytecode.MakeClosure:
		v = value{kind: types.Function, function: inst.Arg}
	case bytecode.CallValue:
		return c.call(s, int(inst.Arg))
	case bytecode.ForNext:
		if pc == 0 || c.instructions[pc-1].Op != bytecode.ForEnter {
			return fmt.Errorf("missing range initializer")
		}
		s.locals[inst.Arg] = scalar(types.Integer)
		v = scalar(types.Boolean)
	case bytecode.Jump, bytecode.JumpBack, bytecode.Halt, bytecode.Return, bytecode.LoopEnter, bytecode.LoopLeave:
		return nil
	default:
		return s.operator(inst)
	}
	s.stack = append(s.stack, v)
	return nil
}

func (c *checkedCode) call(s *state, arity int) error {
	base := len(s.stack) - 1 - arity
	if base < 0 || s.stack[base].kind != types.Function {
		return fmt.Errorf("missing call target")
	}
	idx := s.stack[base].function
	fn := c.program.Functions[idx]
	if int(fn.Arity) != arity {
		return fmt.Errorf("invalid call arity")
	}
	args := s.stack[base+1:]
	for _, arg := range args {
		if !scalarKind(arg.kind) {
			return fmt.Errorf("expected scalar argument")
		}
	}
	r := &c.functions[idx]
	if r.entry == 0 {
		*r = region{entry: int(fn.Entry), end: int(fn.End), params: slices.Clone(args)}
		if err := c.walk(r, fn.Slots); err != nil {
			return err
		}
	}
	if r.result == types.Invalid || !slices.Equal(r.params, args) {
		return fmt.Errorf("unresolved function signature")
	}
	s.stack = append(s.stack[:base], scalar(r.result))
	return nil
}

func (s *state) operator(inst bytecode.Instruction) error {
	n := len(s.stack)
	if n == 0 {
		return fmt.Errorf("stack underflow")
	}
	top := s.stack[n-1].kind
	switch inst.Op {
	case bytecode.Pop:
		s.stack = s.stack[:n-1]
	case bytecode.JumpFalse, bytecode.JumpTrue:
		if top != types.Boolean {
			return fmt.Errorf("condition requires Bool")
		}
		s.stack = s.stack[:n-1]
	case bytecode.Negate:
		if top != types.Integer {
			return fmt.Errorf("negation requires i64")
		}
	case bytecode.Not:
		if top != types.Boolean {
			return fmt.Errorf("not requires Bool")
		}
	case bytecode.Range:
		if top != types.Integer {
			return fmt.Errorf("range requires i64")
		}
		s.stack[n-1] = scalar(types.Range)
	case bytecode.ForEnter:
		if top != types.Range {
			return fmt.Errorf("expected range")
		}
		s.stack = s.stack[:n-1]
	case bytecode.Binary:
		if n < 2 {
			return fmt.Errorf("binary underflow")
		}
		symbol, _ := bytecode.BinarySymbol(inst.Arg)
		k, err := binaryKind(symbol, s.stack[n-2].kind, top)
		if err != nil {
			return err
		}
		s.stack = append(s.stack[:n-2], scalar(k))
	default:
		return fmt.Errorf("unsupported transfer")
	}
	return nil
}

func binaryKind(symbol string, left, right types.Kind) (types.Kind, error) {
	if left != right {
		return types.Invalid, fmt.Errorf("incompatible operands")
	}
	if (symbol == "==" || symbol == "!=") && scalarKind(left) {
		return types.Boolean, nil
	}
	if left != types.Integer {
		return types.Invalid, fmt.Errorf("expected i64")
	}
	switch symbol {
	case "<", ">", "<=", ">=":
		return types.Boolean, nil
	case "+", "-", "*", "/", "%":
		return types.Integer, nil
	default:
		return types.Invalid, fmt.Errorf("unsupported operator %q", symbol)
	}
}
