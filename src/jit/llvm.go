package jit

import (
	"fmt"
	"monkey-go/src/bytecode"
	"monkey-go/src/types"
	"strings"
)

const header = `@fmt_int = private unnamed_addr constant [10 x i8] c"i64:%lld\0A\00"
@fmt_bool = private unnamed_addr constant [11 x i8] c"bool:%lld\0A\00"
@fmt_unit = private unnamed_addr constant [6 x i8] c"unit\0A\00"
@fmt_none = private unnamed_addr constant [6 x i8] c"none\0A\00"
declare i32 @printf(ptr, ...)
declare {i64, i1} @llvm.sadd.with.overflow.i64(i64, i64)
declare {i64, i1} @llvm.ssub.with.overflow.i64(i64, i64)
declare {i64, i1} @llvm.smul.with.overflow.i64(i64, i64)
@fmt_pc = private unnamed_addr constant [6 x i8] c"%lld\0A\00"
declare void @exit(i32) noreturn
define internal void @fault(i32 %code, i64 %pc) noreturn {
  call i32 (ptr, ...) @printf(ptr @fmt_pc, i64 %pc)
  call void @exit(i32 %code)
  unreachable
}
`

type emitter struct {
	strings.Builder
	*checkedCode
}

type instruction struct {
	*emitter
	pc int
	bytecode.Instruction
	stack []value
}
type arithmetic struct {
	*instruction
	slot            int
	op, left, right string
}

func (e *emitter) line(format string, args ...any) { fmt.Fprintf(&e.Builder, format+"\n", args...) }
func lowerProgram(program *bytecode.Program) (string, error) {
	c, err := analyze(program)
	if err != nil {
		return "", err
	}
	e := &emitter{checkedCode: c}
	e.WriteString(header)
	e.region(&c.root, "monkey", program.Slots)
	for i := range c.functions {
		r := &c.functions[i]
		if r.entry != 0 {
			e.region(r, fmt.Sprintf("fn%d", i), program.Functions[i].Slots)
		}
	}
	e.line("define i32 @main() {")
	e.line("  %%answer = call i64 @monkey()")
	format := map[types.Kind]string{types.Invalid: "fmt_none", types.Integer: "fmt_int", types.Unit: "fmt_unit", types.Boolean: "fmt_bool"}[c.root.result]
	e.line("  call i32 (ptr, ...) @printf(ptr @%s, i64 %%answer)", format)
	e.line("  ret i32 0")
	e.line("}")
	return e.String(), nil
}

func (e *emitter) region(r *region, name string, slots uint32) {
	params := make([]string, len(r.params))
	for i := range params {
		params[i] = fmt.Sprintf("i64 %%arg%d", i)
	}
	e.line("define i64 @%s(%s) {", name, strings.Join(params, ", "))
	e.line("entry:")
	for i := range r.maxDepth {
		e.line("  %%s%d = alloca i64", i)
	}
	for i := range slots {
		e.line("  %%local%d = alloca i64", i)
	}
	for i := range params {
		e.line("  store i64 %%arg%d, ptr %%local%d", i, i)
	}
	e.rangeStarts(r)
	for _, pc := range r.pcs {
		if e.instructions[pc].Op == bytecode.ForEnter {
			e.line("  %%index%d = alloca i64", pc)
			e.line("  %%stop%d = alloca i64", pc)
		}
	}
	e.line("  br label %%pc%d", r.entry)
	for _, pc := range r.pcs {
		e.line("pc%d:", pc)
		step := instruction{e, pc, e.instructions[pc], e.inputs[pc].stack}
		step.emit()
	}
	e.line("}")
}

func (e *instruction) load(slot int, name string) string {
	pc := e.pc
	value := fmt.Sprintf("%%v%d_%s", pc, name)
	e.line("  %s = load i64, ptr %%s%d", value, slot)
	return value
}
func (e *emitter) store(slot int, value string) { e.line("  store i64 %s, ptr %%s%d", value, slot) }
func (e *instruction) next()                    { e.line("  br label %%pc%d", e.pc+1) }
func (e *instruction) emit() {
	pc, inst, n := e.pc, e.Instruction, len(e.stack)
	switch inst.Op {
	case bytecode.Constant:
		e.store(n, literalText(e.program.Constants[inst.Arg]))
		e.next()
	case bytecode.Range:
		e.makeRange()
	case bytecode.Pop, bytecode.Reserve, bytecode.LoopEnter, bytecode.LoopLeave:
		e.next()
	case bytecode.Negate:
		arithmetic{e, n - 1, "ssub", "0", e.load(n-1, "rhs")}.checkedArithmetic()
	case bytecode.Not:
		value := e.load(n-1, "rhs")
		e.line("  %%not%d = xor i64 %s, 1", pc, value)
		e.store(n-1, fmt.Sprintf("%%not%d", pc))
		e.next()
	case bytecode.Binary:
		e.binary()
	default:
		e.control()
	}
}
func literalText(l bytecode.Literal) string {
	if l.Kind == types.Integer {
		return fmt.Sprint(l.Integer)
	}
	if l.Kind == types.Boolean && l.Bool {
		return "1"
	}
	return "0"
}
func (e *instruction) control() {
	pc, inst, n := e.pc, e.Instruction, len(e.stack)
	switch inst.Op {
	case bytecode.Jump, bytecode.JumpBack:
		e.line("  br label %%pc%d", inst.Arg)
	case bytecode.JumpFalse, bytecode.JumpTrue:
		value := e.load(n-1, "cond")
		e.line("  %%cond%d = icmp ne i64 %s, 0", pc, value)
		yes, no := pc+1, int(inst.Arg)
		if inst.Op == bytecode.JumpTrue {
			yes, no = no, yes
		}
		e.line("  br i1 %%cond%d, label %%pc%d, label %%pc%d", pc, yes, no)
	case bytecode.Halt, bytecode.Return:
		if n == 0 {
			e.line("  ret i64 0")
			return
		}
		e.line("  ret i64 %s", e.load(n-1, "result"))
	default:
		e.local()
	}
}

func (e arithmetic) checkedArithmetic() {
	pc, slot, op, left, right := e.pc, e.slot, e.op, e.left, e.right
	e.line("  %%pair%d = call {i64, i1} @llvm.%s.with.overflow.i64(i64 %s, i64 %s)", pc, op, left, right)
	e.line("  %%res%d = extractvalue {i64, i1} %%pair%d, 0", pc, pc)
	e.line("  %%ov%d = extractvalue {i64, i1} %%pair%d, 1", pc, pc)
	e.guard("ov", 101)

	e.store(slot, fmt.Sprintf("%%res%d", pc))
	e.next()
}

// Never execute sdiv/srem with zero or with a poison-producing signed
// minimum/-1 pair. Monkey's remainder for that pair is zero.
func (e arithmetic) division() {
	pc, slot, op, left, right := e.pc, e.slot, e.op, e.left, e.right
	e.line("  %%zero%d = icmp eq i64 %s, 0", pc, right)
	zero := 102
	if op == "%" {
		zero = 103
	}
	e.guard("zero", zero)

	e.line("  %%min%d = icmp eq i64 %s, -9223372036854775808", pc, left)
	e.line("  %%minus%d = icmp eq i64 %s, -1", pc, right)
	e.line("  %%special%d = and i1 %%min%d, %%minus%d", pc, pc, pc)
	if op == "/" {
		e.guard("special", 101)

		e.line("  %%quot%d = sdiv i64 %s, %s", pc, left, right)
	} else {
		e.line("  %%safe%d = select i1 %%special%d, i64 1, i64 %s", pc, pc, right)
		e.line("  %%quot%d = srem i64 %s, %%safe%d", pc, left, pc)
	}
	e.store(slot, fmt.Sprintf("%%quot%d", pc))
	e.next()
}

func (e *instruction) guard(flag string, code int) {
	pc := e.pc
	e.line("  br i1 %%%s%d, label %%fault%s%d, label %%after%s%d", flag, pc, flag, pc, flag, pc)
	e.line("fault%s%d:", flag, pc)
	e.line("  call void @fault(i32 %d, i64 %d)", code, pc)
	e.line("  unreachable")
	e.line("after%s%d:", flag, pc)
}

func (e *instruction) local() {
	pc, inst, stack := e.pc, e.Instruction, e.stack
	n := len(stack)
	switch inst.Op {
	case bytecode.Bind, bytecode.Store:
		e.line("  store i64 %s, ptr %%local%d", e.load(n-1, "binding"), inst.Arg)
		e.bindStart(n - 1)
	case bytecode.Load:
		e.line("  %%read%d = load i64, ptr %%local%d", pc, inst.Arg)
		e.store(n, fmt.Sprintf("%%read%d", pc))
		e.loadStart(n)
	case bytecode.MakeClosure:
		e.store(n, fmt.Sprint(inst.Arg))
	case bytecode.CallValue:
		base := n - 1 - int(inst.Arg)
		args := make([]string, inst.Arg)
		for i := range args {
			args[i] = "i64 " + e.load(base+1+i, fmt.Sprintf("argument%d", i))
		}
		e.line("  %%call%d = call i64 @fn%d(%s)", pc, stack[base].function, strings.Join(args, ", "))
		e.store(base, fmt.Sprintf("%%call%d", pc))
	case bytecode.ForEnter:
		e.line("  %%start%d = load i64, ptr %%sStart%d", pc, n-1)
		e.line("  store i64 %%start%d, ptr %%index%d", pc, pc)
		e.line("  store i64 %s, ptr %%stop%d", e.load(n-1, "limit"), pc)
	case bytecode.ForNext:
		e.line("  %%current%d = load i64, ptr %%index%d", pc, pc-1)
		e.line("  %%limit%d = load i64, ptr %%stop%d", pc, pc-1)
		e.line("  %%more%d = icmp slt i64 %%current%d, %%limit%d", pc, pc, pc)
		e.line("  %%next%d = add i64 %%current%d, 1", pc, pc)
		e.line("  store i64 %%next%d, ptr %%index%d", pc, pc-1)
		e.line("  store i64 %%current%d, ptr %%local%d", pc, inst.Arg)
		e.line("  %%active%d = zext i1 %%more%d to i64", pc, pc)
		e.store(n, fmt.Sprintf("%%active%d", pc))
	}
	e.next()
}

func (e *instruction) binary() {
	pc, n, inst := e.pc, len(e.stack), e.Instruction
	left, right := e.load(n-2, "lhs"), e.load(n-1, "rhs")
	op, _ := bytecode.BinarySymbol(inst.Arg)
	switch op {
	case "+", "-", "*":
		arithmetic{e, n - 2, map[string]string{"+": "sadd", "-": "ssub", "*": "smul"}[op], left, right}.checkedArithmetic()
	case "/", "%":
		arithmetic{e, n - 2, op, left, right}.division()
	default:
		pred := map[string]string{"==": "eq", "!=": "ne", "<": "slt", ">": "sgt", "<=": "sle", ">=": "sge"}[op]
		e.line("  %%cmp%d = icmp %s i64 %s, %s", pc, pred, left, right)
		e.line("  %%bool%d = zext i1 %%cmp%d to i64", pc, pc)
		e.store(n-2, fmt.Sprintf("%%bool%d", pc))
		e.next()
	}
}
