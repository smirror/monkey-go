package engine

import "testing"

func TestAlternatingRecursiveSpecializations(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, `enum Alternating<A,B>{End(A),Next(A,Alternating<B,A>)};let xs=Alternating<i64,String>.Next(42,Alternating<String,i64>.Next("x",Alternating<i64,String>.End(7)));match xs{Alternating<i64,String>.End(n)=>n,Alternating<i64,String>.Next(n,Alternating<String,i64>.End(_))=>n,Alternating<i64,String>.Next(n,Alternating<String,i64>.Next(_,Alternating<i64,String>.End(m)))=>n+m,_=>0}`, "49")
	executeTypedWant(t, s, `(xs==Alternating<i64,String>.Next(42,Alternating<String,i64>.Next("x",Alternating<i64,String>.End(7))),Alternating<i64,String>.End(1)==Alternating<i64,i64>.End(1))`, "(true, false)")
	executeTypedWant(t, s, `fn get<A,B>(x:Alternating<A,B>)->A{match x{Alternating<A,B>.End(n)=>n,Alternating<A,B>.Next(n,_)=>n}};(get(xs),get(Alternating<String,i64>.End("ok")))`, "(42, ok)")
}
func TestResetRecursiveLayoutAndUpdates(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, `struct Fixed<T>{value:T,next:Option<Fixed<i64>>};let mut root=Fixed<String>{value:"x",next:some(Fixed{value:41,next:none()})};let old=root;root=Fixed{value:"y",next:some(Fixed{value:42,next:none()})};(root.next.unwrapOr(Fixed{value:0,next:none()}).value,old.next.unwrapOr(Fixed{value:0,next:none()}).value)`, "(42, 41)")
	typedFailureWant(t, s, `struct Bad<T>{next:Bad<i64>}`, "cannot construct a finite value")
	executeTypedWant(t, s, `struct Bad<T>{value:T};Bad{value:42}.value`, "42")
}
func TestFiniteRecursiveModule(t *testing.T) {
	s := NewSession(Options{Typed: true, Modules: ModuleOptions{Source: memoryModules{
		"alt.mk": `enum Alt<A,B>{End(A),Next(Alt<B,A>)};fn make()->Alt<i64,String>{Alt<i64,String>.Next(Alt<String,i64>.End("ok"))};{"Alt":Alt,"make":make}`,
	}}})
	executeTypedWant(t, s, `import alt as lib;match lib.make(){lib.Alt<i64,String>.End(_)=>"end",lib.Alt<i64,String>.Next(lib.Alt<String,i64>.End(s))=>s,_=>"other"}`, "ok")
}
