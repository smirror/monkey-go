// Package vm executes validated version 1 bytecode without AST evaluation.
package vm

import (
	"fmt"
	"monkey-go/src/bytecode"
	"monkey-go/src/diagnostic"
	"monkey-go/src/object"
	"monkey-go/src/token"
)

const DiagnosticKind diagnostic.Kind = "bytecode"

type Result struct {
	Value object.Object
	Diagnostics []diagnostic.Diagnostic
}

type machine struct {
	program *bytecode.Program
	globals []object.Object
	stack []object.Object
	pc int
	loops []loopFrame
	calls []callFrame
}

func Run(program *bytecode.Program) Result {
	if err := program.Validate(); err != nil {
		return failureResult(invalid(err.Error()))
	}
	m := machine{program: program, globals: make([]object.Object, program.Slots)}
	return m.run()
}

func (m *machine) run() Result {
	for {
		pc := m.pc
		inst, err := bytecode.Decode(m.program.Code, pc)
		if err != nil {
			return failureResult(invalid(err.Error()))
		}
		switch inst.Op {
		case bytecode.Halt:
			if len(m.calls)!=0{return failureResult(invalid("Halt inside function"))}
			return m.halt()
		case bytecode.Return:
			if len(m.calls)==0{return m.returnValue(m.program.Spans[pc])}
			if err:=m.returnFromCall();err!=nil{return failureResult(located(err,m.program.Spans[pc]))}
			continue
		}
		m.pc++
		span := m.program.Spans[pc]
		if failure := m.step(inst, span); failure != nil {
			return failureResult(located(failure, span))
		}
	}
}

func (m *machine) halt() Result {
	if len(m.loops)!=0{return failureResult(invalid("active loop at Halt"))}
	switch len(m.stack) {
	case 0:
		return Result{}
	case 1:
		return Result{Value: m.stack[0]}
	default:
		return failureResult(invalid("unbalanced stack at Halt"))
	}
}

func failureResult(failure *object.Error) Result {
	return Result{Diagnostics: []diagnostic.Diagnostic{failure.Diagnostic()}}
}

func invalid(message string) *object.Error {
	return &object.Error{Kind: DiagnosticKind, Message: message}
}

func located(failure *object.Error, span token.Span) *object.Error {
	if failure.Span.Source == nil {
		failure.Span = span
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
	offset := len(m.stack)-int(count)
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
