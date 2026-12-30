package engine

import "testing"

func TestM4HashMapMixedKeyEndToEnd(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, `type UserId i64;type OrderId i64;let h={true:10,i64(1):20,u128(1):30,UserId(1):40,OrderId(1):50,"1":60};(h.len(),h.values())`, "(5, [10, 30, 40, 50, 60])")
	executeTypedWant(t, s, `(h.get(i64(1)),h.get(u128(1)),h.get(UserId(1)),h.get(OrderId(1)),h.get("1"))`, "(Some(30), Some(30), Some(40), Some(50), Some(60))")
	executeTypedWant(t, s, `let mut copy=h;copy[UserId(1)]=99;(copy.get(UserId(1)),h.get(UserId(1)),copy.get(OrderId(1)))`, "(Some(99), Some(40), Some(50))")
	typedFailureWant(t, s, `{1.0:2}`, "hashable")
}

func TestM4DynamicOpaqueImplementation(t *testing.T) {
	files := memoryModules{"private.mk": `interface Reader{read(self)->i64};struct Hidden{value:i64};impl Hidden:Reader{read(self){self.value}};fn make(n:i64)->dyn Reader{Hidden{value:n}};{"Reader":Reader,"make":make}`}
	s := NewSession(Options{Typed: true, Modules: ModuleOptions{Source: files}})
	executeTypedWant(t, s, `import private as lib;let a=lib.make(42);let b=lib.make(42);(a.read(),a==b)`, "(42, true)")
	executeTypedWant(t, s, `let mut current=a;current=lib.make(21);(a.read(),current.read())`, "(42, 21)")
	typedFailureWant(t, s, `a.value`, "unknown field")
}

func TestM4GuardSubjectSnapshot(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, `let mut n=some(42);match n{Some(x) if if(true){n=none();false}else{true}=>0,Some(x)=>x,None=>-1}`, "42")
	executeTypedWant(t, s, "n", "None")
}
