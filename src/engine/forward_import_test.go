package engine

import "testing"

func TestForwardNominalsAcrossLiteralImport(t *testing.T) {
	files := memoryModules{
		"lib.mk":   `struct Point{x:i64};{"Point":Point}`,
		"other.mk": `struct Point{x:String};{"Point":Point}`,
		"bad.mk":   `struct Point{x:i64};1/0;{"Point":Point}`,
	}
	s := NewSession(Options{Typed: true, Modules: ModuleOptions{Source: files}})
	executeTypedWant(t, s, `struct A{next:Option<B>,point:lib.Point};import lib as lib;struct B{parent:Option<A>};A{next:none(),point:lib.Point{x:42}}.point.x`, "42")
	executeTypedWant(t, s, `struct C{point:later.Point};import lib as later;C{point:later.Point{x:43}}.point.x`, "43")
	typedFailureWant(t, s, `struct D{p:future.Point};future;import lib as future;D{p:future.Point{x:1}}`, "identifier not found")
	typedFailureWant(t, s, `struct E{p:amb.Point};import lib as amb;import other as amb;E{p:amb.Point{x:"x"}}`, "ambiguous forward module qualifier")
	executeTypedWant(t, s, `struct F{p:lib.Point};import other as lib;F{p:later.Point{x:42}}.p.x`, "42")
}

func TestForwardImportDoesNotInitializeOnTypeResolution(t *testing.T) {
	s := NewSession(Options{Typed: true, Modules: ModuleOptions{Source: memoryModules{"bad.mk": `struct P{x:i64};1/0;{"P":P}`}}})
	// The return prevents execution of the import; static layout checking
	// still resolves its descriptor and no runtime failure is triggered.
	executeTypedWant(t, s, `struct A{p:bad.P};return 42;import bad as bad;0`, "42")
	typedFailureWant(t, s, `bad`, "identifier not found")
}
