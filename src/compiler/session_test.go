package compiler

import (
	"bytes"
	"monkey-go/src/bytecode"
	"monkey-go/src/engine"
	"strings"
	"testing"
)

func TestCompilerSessionPreservesImageAndGenerics(t *testing.T) {
	analysis := engine.NewTypeSession()
	var s Session
	first := compileSessionSource(t, &s, analysis, "let n=40;fn id<T>(x:T)->T{x};()")
	second := compileSessionSource(t, &s, analysis, "id(n+2)")
	if !bytes.HasPrefix(second.Code, first.Code) {
		t.Fatal("previous instruction addresses changed")
	}
	third := compileSessionSource(t, &s, analysis, "id(true)")
	if !bytes.HasPrefix(third.Code, second.Code) {
		t.Fatal("previous specialization changed")
	}
	if len(third.Functions) != 2 {
		t.Fatal("missing specialization", len(third.Functions))
	}
}

func compileSessionSource(t *testing.T, s *Session, analysis *engine.TypeSession, source string) *bytecode.Program {
	t.Helper()
	checked := analysis.Analyze("repl.mk", source)
	p, reports := s.Compile(checked)
	if len(reports) != 0 {
		t.Fatal(reports)
	}
	return p
}

func TestCompilerSessionRejectsWithoutCommit(t *testing.T) {
	analysis := engine.NewTypeSession()
	var s Session
	first := compileSessionSource(t, &s, analysis, "let n=42")
	if _, reports := s.Compile(nil); len(reports) == 0 {
		t.Fatal("nil analysis accepted")
	}
	staged := analysis.Fork()
	if _, reports := s.Compile(staged.Analyze("repl.mk", "["+strings.Repeat("1,", bytecode.MaxStack)+"1;]")); len(reports) == 0 {
		t.Fatal("unsupported source accepted")
	}
	second := compileSessionSource(t, &s, analysis, "n")
	if !bytes.HasPrefix(second.Code, first.Code) {
		t.Fatal("rejected source mutated image")
	}
	bindings := s.ExecutedBindings(func(slot uint32) bool { return slot == 0 })
	if len(bindings) != 1 {
		t.Fatal(bindings)
	}
}
