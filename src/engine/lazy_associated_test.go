package engine

import "testing"

func TestLazyAssociatedFunctionCalls(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, `struct P{x:i64};impl P { skip(lazy x:i64)->i64{42} twice(lazy x:i64)->i64{x+x} relay(lazy x:i64)->i64{P.twice(x)} };P.skip(1/0)`, "42")
	executeTypedWant(t, s, `let mut n=0;P.twice(n+=1)*10+n`, "32")
	executeTypedWant(t, s, `n=0;P.relay(n+=1)*10+n`, "32")
	executeTypedWant(t, s, `let f:fn(lazy i64)->i64=P.skip;f(1/0)`, "42")
	executeTypedWant(t, s, `P.twice(if true{return 21}else{0})`, "42")
	executeTypedWant(t, s, `impl P { keep(lazy x:i64)->fn()->i64{fn()->i64{x}} }; n=0;let read=P.keep(n+=1);read()*10+read()`, "12")
	typedFailureWant(t, s, `outer:while true{P.skip(if true{break outer;}else{0});}`, "loop control target is outside")
}

func TestLazyAssociatedExportAndSpecialization(t *testing.T) {
	s := NewSession(Options{Typed: true, Modules: ModuleOptions{Source: memoryModules{
		"lib.mk": `struct Box<T>{value:T};impl Box { skip(lazy x:T,other:T)->T{other} force<U>(value:T,lazy x:U)->U{x} };{"Box":Box}`,
	}}})
	executeTypedWant(t, s, `import lib as lib;lib.Box<i64>.skip(1/0,42)`, "42")
	executeTypedWant(t, s, `let mut n=0;lib.Box<Bool>.force<i64>(true,n+=1)*10+n`, "11")
	executeTypedWant(t, s, `let f:fn(lazy i64,i64)->i64=lib.Box<i64>.skip;f(1/0,42)`, "42")
}
