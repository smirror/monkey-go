package engine

import "testing"

func TestForwardFieldsWithImportedType(t *testing.T) {
	s := NewSession(Options{Typed: true, Modules: ModuleOptions{Source: memoryModules{
		"lib.mk":   `struct Point{x:i64};{"Point":Point}`,
		"graph.mk": `struct Node{children:Array<Node>};fn make()->Node{Node{children:[]}};{"Node":Node,"make":make}`,
	}}})
	executeTypedWant(t, s, `import lib as lib; struct A{next:Option<lib.Point>}; A{next:some(lib.Point{x:42})}.next.unwrapOr(lib.Point{x:0}).x`, "42")
	executeTypedWant(t, s, `import graph as graph; graph.make()==graph.make()`, "true")
	typedFailureWant(t, s, `struct Bad{next:X};type X Array<X>`, "unknown or unsupported type")
	executeTypedWant(t, s, `struct Bad{next:Option<Bad>};Bad{next:none()}.next`, "None")
}
