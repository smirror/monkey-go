package engine

import "testing"

func TestBareRecordLiteralExecution(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "struct P{x:i64,y:i64};let mut n=0;let p=P{y:n+=1,x:n+=1};let P{x,y}=p;(x,y,n)", "(2, 1, 2)")
	executeTypedWant(t, s, "struct Box<T>{value:T};Box<u8>{value:42}.value", "42")
	executeTypedWant(t, s, "match (P{x:40,y:2}) {P{x,y}=>x+y}", "42")
	executeTypedWant(t, s, "struct Empty{};fn yes(x:Empty)->Bool{true};if yes(Empty{}){42}else{0}", "42")
	typedFailureWant(t, s, "P{x:1}", "missing field")
	typedFailureWant(t, s, "P{x:1,y:2,z:3}", "unknown field")
}

func TestBareRecordModuleQualifier(t *testing.T) {
	files := memoryModules{"lib.mk": "struct Box<T>{value:T}; {\"Box\":Box}"}
	s := NewSession(Options{Typed: true, Modules: ModuleOptions{Source: files}})
	executeTypedWant(t, s, "import lib as lib;lib.Box<i64>{value:42}.value", "42")
}
