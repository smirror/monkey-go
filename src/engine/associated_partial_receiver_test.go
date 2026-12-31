package engine

import "testing"

func TestPublicAssociatedAndDisjointPartialReceivers(t *testing.T) {
	files := memoryModules{"lib.mk": `interface Reader{read(self)->i64};struct Pair<A,B>{first:A,second:B};impl Pair { make(a:A,b:B)->Pair<A,B>{Pair<A,B>{first:a,second:b}} const DEFAULT:i64=42; };impl<T> Pair<i64,T>:Reader{read(self){self.first}};impl<T> Pair<String,T>:Reader{read(self){99}};{"Pair":Pair,"Reader":Reader}`}
	s := NewSession(Options{Typed: true, Modules: ModuleOptions{Source: files}})
	executeTypedWant(t, s, `import lib as lib;fn read<R:lib.Reader>(x:R){x.read()};(read(lib.Pair.make(42,true)),read(lib.Pair.make("x",false)),lib.Pair.DEFAULT)`, "(42, 99, 42)")
}
