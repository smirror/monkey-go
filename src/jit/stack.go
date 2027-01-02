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
	pcs        []int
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
	if count > maxInstructions {
		return nil, subsetError(program, maxInstructions, fmt.Errorf("at most %d instructions", maxInstructions))
	}
	if len(program.Templates)+len(program.Modules) != 0 {
		return nil, subsetError(program, 0, fmt.Errorf("no templates or modules"))
	}
	c := &checkedCode{program: program, instructions: make([]bytecode.Instruction, count), inputs: make([]*state, count), root: region{end: count}, functions: make([]region, len(program.Functions))}
	if err := c.decode(); err != nil {
		return nil, err
	}
	if err := c.walk(&c.root, program.Slots); err != nil {
		return nil, err
	}
	return c, nil
}

func (c *checkedCode) decode() error {
	program := c.program
	for pc := range c.instructions {
		inst, err := bytecode.Decode(program.Code, pc)
		if err != nil {
			return err
		}
		if err = checkInstruction(program, inst); err != nil {
			return subsetError(program, pc, err)
		}
		c.instructions[pc] = inst
	}
	return nil
}

func subsetError(p *bytecode.Program, pc int, cause error) error {
	err := fmt.Errorf("JIT subset at %d: %w", pc, cause)
	if pc < len(p.Spans) {
		s := p.Spans[pc]
		if s.Source != nil {
			return fmt.Errorf("%s:%d:%d: %w", s.Source.Name, s.Start.Line, s.Start.Column, err)
		}
	}
	return err
}

func closureSupported(fn bytecode.Function) bool {
	return len(fn.Captures) == 0 && len(fn.ByName) == 0 && !fn.Thunk
}

func checkInstruction(p *bytecode.Program, inst bytecode.Instruction) error {
	switch inst.Op {
	case bytecode.OpDefer, bytecode.OpDeferEnter, bytecode.OpDeferLeave:
		return fmt.Errorf("unsupported defer statement")
	case bytecode.Constant:
		l := p.Constants[inst.Arg]
		if !supportedLiteral(l) {
			return fmt.Errorf("unsupported constant")
		}
	case bytecode.MakeClosure:
		fn := p.Functions[inst.Arg]
		if !closureSupported(fn) {
			return fmt.Errorf("expected eager capture-free function")
		}
	case bytecode.Range:
		return checkRangeArity(inst.Arg)
	case bytecode.Pop, bytecode.Binary, bytecode.Negate, bytecode.Not, bytecode.Jump, bytecode.JumpFalse, bytecode.JumpTrue, bytecode.Halt, bytecode.Return,
		bytecode.Reserve, bytecode.Bind, bytecode.Load, bytecode.Store, bytecode.CallValue, bytecode.JumpBack, bytecode.LoopEnter, bytecode.LoopLeave, bytecode.ForEnter, bytecode.ForNext:
	default:
		return fmt.Errorf("unsupported opcode %d", inst.Op)
	}
	return nil
}

func checkRangeArity(arity uint32) error {
	if arity != 1 && arity != 2 {
		return fmt.Errorf("expected range(stop) or range(start, stop)")
	}
	return nil
}

func supportedLiteral(l bytecode.Literal) bool { return l.Descriptor == nil && scalarKind(l.Kind) }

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
		r.pcs = append(r.pcs, pc)
		if err := c.step(in, pc); err != nil {
			return subsetError(c.program, pc, err)
		}
	}
	return nil
}

func (c *checkedCode) step(in *state, pc int) error {
	inst := c.instructions[pc]
	r := in.region
	s := state{region: r, stack: slices.Clone(in.stack), locals: slices.Clone(in.locals)}
	if err := c.transfer(&s, pc, inst); err != nil {
		return err
	}
	r.maxDepth = max(r.maxDepth, len(s.stack))
	if inst.Op == bytecode.Return || inst.Op == bytecode.Halt {
		return r.exit(inst.Op, s.stack)
	}
	for _, target := range successors(pc, inst) {
		if err := c.join(pc, target, s); err != nil {
			return err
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
		return r.setResult(types.Invalid)
	}
	kind := stack[n-1].kind
	if !scalarKind(kind) {
		return fmt.Errorf("unsupported return type")
	}
	return r.setResult(kind)
}

func (r *region) setResult(kind types.Kind) error {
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
func (c *checkedCode) join(pc, target int, s state) error {
	r := s.region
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
	return old.merge(s, target <= pc)
}
func (old *state) merge(s state, backEdge bool) error {
	if !slices.Equal(old.stack, s.stack) {
		return fmt.Errorf("incompatible stack join")
	}
	for i, v := range old.locals {
		if v.kind == types.Invalid || v == s.locals[i] {
			continue
		}
		if backEdge {
			return fmt.Errorf("loop changes local type")
		}
		old.locals[i] = value{}
	}
	return nil
}

func (c *checkedCode) transfer(s *state, pc int, inst bytecode.Instruction) error {
	var v value
	switch inst.Op {
	case bytecode.Constant:
		v = scalar(c.program.Constants[inst.Arg].Kind)
	case bytecode.Load, bytecode.Bind, bytecode.Store, bytecode.Reserve:
		return s.binding(inst)
	case bytecode.MakeClosure:
		v = value{kind: types.Function, function: inst.Arg}
	case bytecode.CallValue:
		return c.call(s, int(inst.Arg))
	case bytecode.ForNext:
		if !c.rangeInitialized(pc) {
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

func (c *checkedCode) rangeInitialized(pc int) bool {
	return pc > 0 && c.instructions[pc-1].Op == bytecode.ForEnter && c.inputs[pc-1] != nil
}

func (s *state) binding(inst bytecode.Instruction) error {
	switch inst.Op {
	case bytecode.Load:
		v := s.locals[inst.Arg]
		if v.kind == types.Invalid {
			return fmt.Errorf("uninitialized slot")
		}
		s.stack = append(s.stack, v)
	case bytecode.Reserve:
		s.locals[inst.Arg] = value{}
	default:
		if len(s.stack) == 0 {
			return fmt.Errorf("store underflow")
		}
		s.locals[inst.Arg] = s.stack[len(s.stack)-1]
	}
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
	if err := scalarArguments(args); err != nil {
		return err
	}
	r := &c.functions[idx]
	if err := c.resolve(r, fn, args); err != nil {
		return err
	}
	s.stack = append(s.stack[:base], scalar(r.result))
	return nil
}
func scalarArguments(args []value) error {
	for _, arg := range args {
		if !scalarKind(arg.kind) {
			return fmt.Errorf("expected scalar argument")
		}
	}
	return nil
}

func (c *checkedCode) resolve(r *region, fn bytecode.Function, args []value) error {
	if r.entry == 0 {
		*r = region{entry: int(fn.Entry), end: int(fn.End), params: slices.Clone(args)}
		if err := c.walk(r, fn.Slots); err != nil {
			return err
		}
	}
	if r.result == types.Invalid || !slices.Equal(r.params, args) {
		return fmt.Errorf("unresolved function signature")
	}
	return nil
}

var operandKinds = map[bytecode.Opcode]types.Kind{
	bytecode.JumpFalse: types.Boolean, bytecode.JumpTrue: types.Boolean, bytecode.Not: types.Boolean,
	bytecode.Negate: types.Integer, bytecode.Range: types.Integer, bytecode.ForEnter: types.Range,
}

func (s *state) operator(inst bytecode.Instruction) error {
	n := len(s.stack)
	if n == 0 {
		return fmt.Errorf("stack underflow")
	}
	if want, ok := operandKinds[inst.Op]; ok && s.stack[n-1].kind != want {
		return fmt.Errorf("unexpected operand for opcode %d", inst.Op)
	}
	switch inst.Op {
	case bytecode.Pop, bytecode.JumpFalse, bytecode.JumpTrue, bytecode.ForEnter:
		s.stack = s.stack[:n-1]
	case bytecode.Range:
		return s.makeRange(inst.Arg)
	case bytecode.Binary:
		return s.binary(inst)
	}
	return nil
}

func (s *state) makeRange(arity uint32) error {
	base := len(s.stack) - int(arity)
	if base < 0 || s.stack[base].kind != types.Integer {
		return fmt.Errorf("expected integer range start")
	}
	s.stack = append(s.stack[:base], scalar(types.Range))
	return nil
}

func (s *state) binary(inst bytecode.Instruction) error {
	n := len(s.stack)
	if n < 2 {
		return fmt.Errorf("binary underflow")
	}
	symbol, _ := bytecode.BinarySymbol(inst.Arg)
	k, err := binaryKind(symbol, s.stack[n-2].kind, s.stack[n-1].kind)
	if err != nil {
		return err
	}
	s.stack = append(s.stack[:n-2], scalar(k))
	return nil
}

func equality(symbol string) bool { return symbol == "==" || symbol == "!=" }

func binaryKind(symbol string, left, right types.Kind) (types.Kind, error) {
	if left != right {
		return types.Invalid, fmt.Errorf("incompatible operands")
	}
	if equality(symbol) && scalarKind(left) {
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
