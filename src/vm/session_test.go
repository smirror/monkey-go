package vm

import (
	"monkey-go/src/bytecode"
	"monkey-go/src/token"
	"monkey-go/src/types"
	"testing"
)

func TestVMSessionAppendKeepsRoot(t *testing.T) {
	s := NewSession(Options{})
	p := programForTest(t, bytecode.Instruction{Op: bytecode.Constant}, bytecode.Instruction{Op: bytecode.Bind}, bytecode.Instruction{Op: bytecode.Halt})
	r, ok := s.Append(p)
	if !ok || len(r.Diagnostics) != 0 || !s.InitializedRootSlot(0) {
		t.Fatal(r)
	}
	q := appendLoadProgram(t, p)
	r, ok = s.Append(q)
	if !ok || len(r.Diagnostics) != 0 || r.Value.Inspect() != "1" {
		t.Fatal(r)
	}
	if _, ok := s.Append(q); ok {
		t.Fatal("replayed image")
	}
}

func appendLoadProgram(t *testing.T, p *bytecode.Program) *bytecode.Program {
	t.Helper()
	q := *p
	code, err := bytecode.Encode([]bytecode.Instruction{{Op: bytecode.Load}, {Op: bytecode.Halt}})
	if err != nil {
		t.Fatal(err)
	}
	q.Code = append(append([]byte(nil), p.Code...), code...)
	q.Spans = append(append([]token.Span(nil), p.Spans...), token.Span{}, token.Span{})
	return &q
}

func TestVMSessionRejectsChangedPool(t *testing.T) {
	s := NewSession(Options{})
	p := programForTest(t, bytecode.Instruction{Op: bytecode.Constant}, bytecode.Instruction{Op: bytecode.Halt})
	if _, ok := s.Append(p); !ok {
		t.Fatal("first image rejected")
	}
	q := *p
	q.Code = append(append([]byte(nil), p.Code...), p.Code...)
	q.Spans = make([]token.Span, 4)
	q.Constants = []bytecode.Literal{{Kind: types.Integer, Integer: 42}}
	if _, ok := s.Append(&q); ok {
		t.Fatal("changed constant pool accepted")
	}
}

func TestSessionRejectsChangesToEarlierMacroTraces(t *testing.T) {
	s := NewSession(Options{})
	p := programForTest(t, bytecode.Instruction{Op: bytecode.Constant}, bytecode.Instruction{Op: bytecode.Bind}, bytecode.Instruction{Op: bytecode.Halt})
	site := bytecode.MacroSite{Start: 0, End: 1}
	site.Frame.Name = "first"
	p.MacroSites = []bytecode.MacroSite{site}
	if r, ok := s.Append(p); !ok {
		t.Fatal(r)
	}
	q := appendLoadProgram(t, p)
	q.MacroSites = nil
	if _, ok := s.Append(q); ok {
		t.Fatal("removed previous source range")
	}
	q.MacroSites = []bytecode.MacroSite{site, site}
	if _, ok := s.Append(q); ok {
		t.Fatal("added a trace to earlier code")
	}
	q.MacroSites[1].Start, q.MacroSites[1].End = 3, 4
	if r, ok := s.Append(q); !ok {
		t.Fatal(r)
	}
}
