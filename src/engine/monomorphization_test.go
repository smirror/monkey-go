package engine

import (
	"monkey-go/src/object"
	"testing"
)

func TestCheckedGenericSpecializationAndCache(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, `struct Box<T>{value:T}; fn wrap<T>(x:T)->Box<T>{Box<T>{value:x}}; wrap(42).value`, "42")
	executeTypedWant(t, s, `wrap("text").value`, "text")
	executeTypedWant(t, s, `wrap(7).value`, "7")
	value, ok := s.env.Get("wrap")
	if !ok {
		t.Fatal("missing closure")
	}
	fn := value.(*object.Function)
	if len(fn.Specializations) != 2 {
		t.Fatalf("want 2 concrete instances, got %d", len(fn.Specializations))
	}
	executeTypedWant(t, s, `let f:fn(i64)->Box<i64>=wrap; f(8).value`, "8")
	if len(fn.Specializations) != 2 {
		t.Fatal("contextual specialization missed cache")
	}
	executeTypedWant(t, s, `[1,2].map(wrap).map(fn(x){x.value})`, "[1, 2]")
	executeTypedWant(t, s, `fn make(x){Box{value:x}}; make(true).value`, "true")
}
func TestGenericEnumConstructionAndMatching(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, `enum Choice<T>{Empty,Value(T)}; fn make<T>(x:T)->Choice<T>{Choice<T>.Value(x)}; fn unwrap<T>(x:Choice<T>,fallback:T)->T{match x{Choice<T>.Empty=>fallback,Choice<T>.Value(v)=>v}}; (unwrap(make(42),0),unwrap(make("yes"),"no"))`, "(42, yes)")
	executeTypedWant(t, s, `fn empty<T>(x:T)->Choice<T>{Choice<T>.Empty}; (empty(1)==Choice<i64>.Empty,empty("x")==Choice<String>.Empty,empty(1)==Choice<String>.Empty)`, "(true, true, false)")
	executeTypedWant(t, s, `fn nested<T>(x:T)->Choice<Choice<T>>{Choice<Choice<T>>.Value(Choice<T>.Value(x))}; match nested(42){Choice<Choice<i64>>.Empty=>0,Choice<Choice<i64>>.Value(v)=>unwrap(v,0)}`, "42")
}
func TestGenericSpecializationCapturesAndRecursion(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, `struct Box<T>{value:T}; let mut n=0; fn wrap<T>(x:T)->Box<T>{n+=1;Box<T>{value:x}}; (wrap(42).value,wrap("x").value,n)`, "(42, x, 2)")
	executeTypedWant(t, s, `fn make<T>(x:T)->fn()->Box<T>{fn(){Box<T>{value:x}}}; let a=make(42); let b=make("x"); (a().value,b().value)`, "(42, x)")
	executeTypedWant(t, s, `fn repeat<T>(x:T,n:i64)->Box<T>{if(n==0){Box<T>{value:x}}else{repeat<T>(x,n-1)}}; repeat("ok",3).value`, "ok")
	executeTypedWant(t, s, `fn use(f:fn<U>(U)->Box<U>)->String{f(1); f("yes").value}; use(wrap)`, "yes")
}
func TestGenericSpecializationModuleBoundary(t *testing.T) {
	files := memoryModules{"lib.mk": `struct Box<T>{value:T}; fn wrap<T>(x:T)->Box<T>{Box<T>{value:x}}; {"Box":Box,"wrap":wrap}`}
	s := NewSession(Options{Typed: true, Modules: ModuleOptions{Source: files}})
	executeTypedWant(t, s, `import lib as lib; (lib.wrap<i64>(42).value,lib.wrap("text").value)`, "(42, text)")
}
