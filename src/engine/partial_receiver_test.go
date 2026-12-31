package engine

import "testing"

func TestPartialReceiverAcrossModules(t *testing.T) {
	files := memoryModules{"lib.mk": `interface Reader{read(self)->i64};struct Pair<A,B>{first:A,second:B};method<T> Pair<String,T>.get(self)->T{self.second};impl<T> Pair<i64,T>:Reader{read(self){self.first}};fn make<A,B>(a:A,b:B)->Pair<A,B>{Pair<A,B>{first:a,second:b}};{"Pair":Pair,"Reader":Reader,"make":make}`}
	s := NewSession(Options{Typed: true, Modules: ModuleOptions{Source: files}})
	executeTypedWant(t, s, `import lib as lib;fn read<R:lib.Reader>(x:R){x.read()};(lib.make("x",42).get(),read(lib.make(42,true)))`, "(42, 42)")
	typedFailureWant(t, s, `lib.make(1,42).get()`, "unknown field")
}

func TestDisjointPartialReceiversAcrossModules(t *testing.T) {
	files := memoryModules{"lib.mk": `interface Reader{read(self)->i64};struct Pair<A,B>{first:A,second:B};impl<T> Pair<i64,T>:Reader{read(self){self.first}};impl<T> Pair<String,T>:Reader{read(self){99}};method<T> Pair<i64,T>.get(self)->i64{self.first};method<T> Pair<String,T>.get(self)->i64{99};fn make<A,B>(a:A,b:B)->Pair<A,B>{Pair<A,B>{first:a,second:b}};{"Pair":Pair,"Reader":Reader,"make":make}`}
	s := NewSession(Options{Typed: true, Modules: ModuleOptions{Source: files}})
	executeTypedWant(t, s, `import lib as lib;fn read<R:lib.Reader>(x:R){x.read()};(lib.make(42,true).get(),lib.make("x",false).get(),read(lib.make(42,true)),read(lib.make("x",false)))`, "(42, 99, 42, 99)")
	typedFailureWant(t, s, `lib.make(false,42).get()`, "unknown field")
}
