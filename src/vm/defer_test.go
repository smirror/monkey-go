package vm

import (
	"bytes"
	"monkey-go/src/bytecode"
	"monkey-go/src/object"
	"monkey-go/src/token"
	"monkey-go/src/types"
	"strings"
	"testing"
)

func deferProgram(t *testing.T, bodies ...[]bytecode.Instruction) *bytecode.Program {
	t.Helper()
	code := []bytecode.Instruction{{Op: bytecode.Call}}
	var functions []bytecode.Function
	for _, body := range bodies {
		entry := uint32(len(code) + 1)
		end := entry + uint32(len(body))
		functions = append(functions, bytecode.Function{Entry: entry, End: end})
		code = append(code, bytecode.Instruction{Op: bytecode.Jump, Arg: end})
		code = append(code, body...)
	}
	p := programForTest(t, append(code, bytecode.Instruction{Op: bytecode.Halt})...)
	p.Functions = functions
	p.Constants = append(p.Constants, bytecode.Literal{Kind: types.Integer, Integer: 2})
	source := &token.Source{Name: "defer.monkey"}
	for i := range p.Spans {
		p.Spans[i] = token.Span{Source: source, Start: token.Position{Line: i + 1}}
	}
	return p
}

func TestDeferLeaveAndReturnPreserveOperands(t *testing.T) {
	p := deferProgram(t, []bytecode.Instruction{
		{Op: bytecode.OpDeferEnter}, {Op: bytecode.Constant}, {Op: bytecode.OpDefer}, {Op: bytecode.Print, Arg: 1}, {Op: bytecode.Pop},
		{Op: bytecode.OpDeferEnter}, {Op: bytecode.Constant, Arg: 1}, {Op: bytecode.OpDefer}, {Op: bytecode.Print, Arg: 1}, {Op: bytecode.Pop},
		{Op: bytecode.Constant}, {Op: bytecode.Constant, Arg: 1}, {Op: bytecode.OpDeferLeave},
		{Op: bytecode.Tuple, Arg: 2}, {Op: bytecode.Return},
	})
	var out bytes.Buffer
	got := RunWithOptions(p, Options{Stdout: &out})
	if len(got.Diagnostics) != 0 || out.String() != "2\n1\n" || got.Value.Inspect() != "(1, 2)" {
		t.Fatal(got, out.String())
	}
}

func TestDeferNestedFailureOrderAndLocations(t *testing.T) {
	p := deferProgram(t, []bytecode.Instruction{
		{Op: bytecode.OpDeferEnter}, {Op: bytecode.Constant}, {Op: bytecode.OpDefer}, {Op: bytecode.Print, Arg: 1}, {Op: bytecode.Pop},
		{Op: bytecode.MakeClosure, Arg: 1}, {Op: bytecode.OpDefer}, {Op: bytecode.CallValue}, {Op: bytecode.Pop},
		{Op: bytecode.MatchFail}, {Op: bytecode.Return},
	}, []bytecode.Instruction{
		{Op: bytecode.OpDeferEnter}, {Op: bytecode.Constant, Arg: 1}, {Op: bytecode.OpDefer}, {Op: bytecode.Print, Arg: 1}, {Op: bytecode.Pop},
		{Op: bytecode.MatchFail}, {Op: bytecode.Return},
	})
	// With no output grant both deferred prints fail too.
	got := Run(p)
	want := []int{11, 19, 17, 5}
	if len(got.Diagnostics) != len(want) {
		t.Fatal(got)
	}
	for i, pc := range want {
		if got.Diagnostics[i].Span != p.Spans[pc] {
			t.Fatalf("failure %d: %+v", i, got.Diagnostics)
		}
	}
	if frames := got.Diagnostics[1].Stack; len(frames) != 1 || frames[0].Span != p.Spans[9] {
		t.Fatal(frames)
	}
	var out bytes.Buffer
	s := NewSession(Options{Stdout: &out})
	got, ok := s.Append(p)
	d := s.machine.defers
	if !ok || len(got.Diagnostics) != 2 || out.String() != "2\n1\n" || len(d.calls)+len(d.scopes)+d.operands != 0 {
		t.Fatal(got, out.String(), d)
	}
}

func TestDeferMemberRequiresUnitAndContinues(t *testing.T) {
	member, _, _ := bytecode.CollectionMemberOperand("len")
	p := deferProgram(t, []bytecode.Instruction{
		{Op: bytecode.OpDeferEnter}, {Op: bytecode.Constant}, {Op: bytecode.OpDefer}, {Op: bytecode.Print, Arg: 1}, {Op: bytecode.Pop},
		{Op: bytecode.Array}, {Op: bytecode.OpDefer}, {Op: bytecode.CollectionMember, Arg: member},
		{Op: bytecode.OpDeferLeave}, {Op: bytecode.Return},
	})
	var out bytes.Buffer
	got := RunWithOptions(p, Options{Stdout: &out})
	if len(got.Diagnostics) != 1 || !strings.Contains(got.Diagnostics[0].Message, "Unit") || out.String() != "1\n" {
		t.Fatal(got, out.String())
	}
}

func TestDeferredRecursionSharesCallLimit(t *testing.T) {
	// Recursively deferred calls must not restart the machine's depth budget.
	// A failed call still leaves one builtin cleanup per live frame.
	p := deferProgram(t, []bytecode.Instruction{
		{Op: bytecode.OpDeferEnter}, {Op: bytecode.Constant}, {Op: bytecode.OpDefer}, {Op: bytecode.Print, Arg: 1}, {Op: bytecode.Pop},
		{Op: bytecode.MakeClosure}, {Op: bytecode.OpDefer}, {Op: bytecode.CallValue}, {Op: bytecode.Return},
	})
	var out bytes.Buffer
	got := RunWithOptions(p, Options{Stdout: &out})
	if len(got.Diagnostics) != 1 || !strings.Contains(got.Diagnostics[0].Message, "call stack overflow") || out.String() != strings.Repeat("1\n", bytecode.MaxCallDepth) {
		t.Fatal(got, out.String())
	}
}

func TestDeferPropagationAndRegistrationBounds(t *testing.T) {
	var out bytes.Buffer
	m := newMachine(Options{Stdout: &out})
	m.program = programForTest(t, bytecode.Instruction{Op: bytecode.Print, Arg: 1}, bytecode.Instruction{Op: bytecode.Halt})
	m.calls = []callFrame{{}}
	if err := m.deferStep(bytecode.OpDeferEnter); err != nil {
		t.Fatal(err)
	}
	m.stack = []object.Object{&object.Integer{Value: 2}}
	if err := m.deferStep(bytecode.OpDefer); err != nil {
		t.Fatal(err)
	}
	none := &object.Option{}
	m.stack = append(m.stack, none)
	if err := m.propagate(); err != nil || len(m.stack) != 1 || m.stack[0] != none || out.String() != "2\n" {
		t.Fatal(err, m.stack, out.String())
	}
	m.pc = 0
	m.calls = []callFrame{{}}
	if err := m.deferStep(bytecode.OpDeferEnter); err != nil {
		t.Fatal(err)
	}
	m.defers.calls = make([]deferredCall, bytecode.MaxStack)
	if err := m.deferStep(bytecode.OpDefer); err == nil || !strings.Contains(err.Message, "overflow") {
		t.Fatal(err)
	}
}
