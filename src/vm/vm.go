// Package vm executes validated version 1 bytecode without AST evaluation.
package vm

import (
	"fmt"
	"io"
	"monkey-go/src/builtin"
	"monkey-go/src/bytecode"
	"monkey-go/src/diagnostic"
	"monkey-go/src/evaluator"
	"monkey-go/src/fileio"
	"monkey-go/src/object"
	"monkey-go/src/programio"
	"monkey-go/src/token"
)

const DiagnosticKind diagnostic.Kind = "bytecode"

type Result struct {
	Value       object.Object
	Diagnostics []diagnostic.Diagnostic
}

// Options defines per-session capabilities. A zero Files grant denies all file I/O.
// A nil Stdout does not grant output. Run retains the no-output default.
type Options struct {
	Trace  object.RuntimeTrace
	Stdout io.Writer
	Args   []string
	Stdin  *programio.Lines
	Files  fileio.Access
	// CallI64 grants std:host calls to this session and its imports.
	CallI64 builtin.I64Host
}

type machine struct {
	cleanup        func(token.Span, bool)
	stdout         io.Writer
	arguments      *object.Builtin
	input          object.BuiltinFunction
	stdin          *programio.Lines
	files          fileio.Access
	host           object.BuiltinFunction
	program        *bytecode.Program
	globals        []object.Object
	stack          []object.Object
	pc             int
	loops          []loopFrame
	calls          []callFrame
	defers         deferStack
	dynamicMethods map[dynamicKey]*compiledClosure
	moduleCache    map[uint32]*object.Record
	loadingModules map[uint32]bool
}

func Run(program *bytecode.Program) Result {
	return RunWithOptions(program, Options{})
}

func RunWithOptions(program *bytecode.Program, options Options) Result {
	if err := program.Validate(); err != nil {
		return failureResult(invalid(err.Error()))
	}
	m := newMachine(options)
	m.program = program
	m.globals = make([]object.Object, program.Slots)
	return m.run()
}

func newMachine(options Options) *machine {
	return &machine{
		cleanup: options.Trace.Cleanup, stdout: options.Stdout,
		arguments: evaluator.ObservedArgsBuiltin(options.Args, options.Trace.Args),
		input:     sessionInput(options), stdin: options.Stdin, files: options.Files,
		host: options.CallI64.Observed(options.Trace.HostSelector),
	}
}

func (m *machine) run() Result {
	for {
		pc := m.pc
		inst, err := bytecode.Decode(m.program.Code, pc)
		if err != nil {
			return m.tracedFailure(invalid(err.Error()))
		}
		switch inst.Op {
		case bytecode.Halt:
			if len(m.calls) != 0 {
				return m.tracedFailure(invalid("Halt inside function"))
			}
			return m.halt()
		case bytecode.Return:
			if len(m.calls) == 0 {
				return m.returnValue(m.program.Spans[pc])
			}
			if err := m.returnFromCall(); err != nil {
				return m.tracedFailure(located(err, m.program.Spans[pc]))
			}
			continue
		}
		m.pc++
		span := m.program.Spans[pc]
		if failure := m.step(inst, span); failure != nil {
			return m.tracedFailure(located(failure, span))
		}
	}
}

func (m *machine) halt() Result {
	if len(m.loops) != 0 {
		return failureResult(invalid("active loop at Halt"))
	}
	switch len(m.stack) {
	case 0:
		return Result{}
	case 1:
		return Result{Value: m.stack[0]}
	default:
		return failureResult(invalid("unbalanced stack at Halt"))
	}
}

// The failing instruction can be inside a callback. The active pc and
// each saved return pc point just past the instruction in that frame.
func (m *machine) tracedFailure(failure *object.Error) Result {
	return failureResult(m.unwind(failure, 0))
}

// A failed deferred invocation must stop at its registering frame, so the
// remaining calls there can still run. Trace before releasing any frames.
func (m *machine) unwind(failure *object.Error, depth int) *object.Error {
	out := *failure
	out.Stack = m.macroFrames(append([]diagnostic.Frame(nil), failure.Stack...), m.pc-1)
	for i := len(m.calls) - 1; i >= depth; i-- {
		caller := &m.calls[i]
		if caller.traced {
			out.Stack = append(out.Stack, m.callSite(caller))
		}
		out.Stack = m.macroFrames(out.Stack, caller.pc-1)
	}
	failure = &out
	for len(m.calls) > depth {
		failure = m.drainFrame(failure)
		m.restoreCaller()
	}
	return failure
}

func (m *machine) macroFrames(stack []diagnostic.Frame, pc int) []diagnostic.Frame {
	sites := m.program.MacroSites
	for i := len(sites) - 1; i >= 0; i-- {
		if sites[i].Start <= pc && pc < sites[i].End {
			stack = append(stack, sites[i].Frame)
		}
	}
	return stack
}

// The saved return PC points just past the call. Resolve the immutable
// program metadata here so successful calls don't allocate trace frames.
func (m *machine) callSite(caller *callFrame) diagnostic.Frame {
	pc := caller.pc - 1
	name := m.program.CallNames[pc]
	if caller.module != 0 {
		name = "import"
	} else if name == "" {
		name = "<anonymous>"
	}
	frame := diagnostic.Frame{Name: name}
	if pc >= 0 && pc < len(m.program.Spans) {
		frame.Span = m.program.Spans[pc]
	}
	return frame
}

func failureResult(failure *object.Error) Result {
	return Result{Diagnostics: failure.Diagnostics()}
}

func invalid(message string) *object.Error {
	return &object.Error{Kind: DiagnosticKind, Message: message}
}

func located(failure *object.Error, span token.Span) *object.Error {
	if failure.Span.Source == nil {
		copy := *failure
		copy.Span = span
		return &copy
	}
	return failure
}

func (m *machine) push(value object.Object) *object.Error {
	if err, ok := value.(*object.Error); ok {
		return err
	}
	if len(m.stack) >= bytecode.MaxStack {
		return invalid("stack overflow")
	}
	m.stack = append(m.stack, value)
	return nil
}

func (m *machine) take(count uint32) ([]object.Object, *object.Error) {
	if uint64(count) > uint64(len(m.stack)) {
		return nil, invalid(fmt.Sprintf("stack underflow: need %d values", count))
	}
	offset := len(m.stack) - int(count)
	values := m.stack[offset:]
	m.stack = m.stack[:offset]
	return values, nil
}

// A source-level return abandons pending expression operands in this frame.
func (m *machine) returnValue(span token.Span) Result {
	values, failure := m.take(1)
	if failure != nil {
		return failureResult(located(failure, span))
	}
	return Result{Value: values[0]}
}

func sessionInput(options Options) object.BuiltinFunction {
	out := options.Stdout
	if out == nil {
		out = io.Discard
	}
	return builtin.Input(options.Stdin, out)
}
