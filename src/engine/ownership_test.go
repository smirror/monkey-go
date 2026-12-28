package engine

import (
	"strings"
	"testing"
)

func TestTypedOwnershipBoundary(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, `struct Open{}; affine struct Ticket<S>{id:i64}; fn take<S>(t:Ticket<S>){t.id}; ()`, "()")
	typedFailureWant(t, s, `let t=Ticket<Open>{id:1}; take(t); take(t)`, "already moved")
	typedFailureWant(t, s, `t`, "identifier not found")
	executeTypedWant(t, s, `let t=Ticket<Open>{id:42}; take(t)`, "42")
	typedFailureWant(t, s, `take(t)`, "another scope")
	executeTypedWant(t, s, `take(Ticket<Open>{id:43})`, "43")
}

func TestTypedOwnershipModuleBoundary(t *testing.T) {
	files := memoryModules{"lib.mk": `affine struct Ticket{}; {"Ticket":Ticket}`}
	s := NewSession(Options{Typed: true, Modules: ModuleOptions{Source: files}})
	result := s.Execute("entry.mk", `import("lib.mk")`)
	if len(result.Diagnostics) == 0 || !strings.Contains(result.Diagnostics[0].Message, "ownership declarations") {
		t.Fatal(result.Diagnostics)
	}
}

func TestTypedLinearOwnership(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, `struct Open{}; linear struct File<S>{id:i64}; fn pass<S>(f:File<S>){return f}; fn close(f:File<Open>){f.id}; ()`, "()")
	typedFailureWant(t, s, `let file=File<Open>{id:42}; ()`, "linear value file not consumed")
	executeTypedWant(t, s, `close(pass(File<Open>{id:42}))`, "42")
	executeTypedWant(t, s, `linear struct Ticket{}; fn finish(t:Ticket){let Ticket{}=t; ()}; finish(Ticket{})`, "()")
}
