package typecheck_test

import "testing"

func TestFiniteChangingRecursiveTypes(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{`struct Swap<A,B>{first:A,next:Option<Swap<B,A>>};Swap<i64,String>{first:42,next:none()}`, "Swap<i64,String>"},
		{`struct Fixed<T>{value:T,next:Option<Fixed<i64>>};Fixed<String>{value:"x",next:some(Fixed{value:42,next:none()})}`, "Fixed<String>"},
		{`struct Dup<A,B>{first:A,next:Option<Dup<A,A>>};Dup<i64,String>{first:42,next:none()}`, "Dup<i64,String>"},
		{`struct A<T>{next:Option<B<Array<T>>>};struct B<U>{next:Option<A<i64>>};A<String>{next:none()}`, "A<String>"},
		{`struct Root{child:Branch<i64>};struct Branch<T>{next:Other<Array<T>>};struct Other<U>{parent:Option<Root>};Root{child:Branch{next:Other{parent:none()}}}`, "Root"},
		{`enum Alternating<A,B>{End(A),Next(A,Alternating<B,A>)};Alternating<i64,String>.Next(42,Alternating<String,i64>.End("x"))`, "Alternating<i64,String>"},
		{`struct A<T>{next:Option<B<T,i64>>};struct B<U,V>{next:Option<A<V>>};A<String>{next:none()}`, "A<String>"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
}
func TestChangingRecursiveRejections(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{`struct A<T>{next:Option<B<Array<T>>>};struct B<U>{next:Option<A<U>>}`, "growing type argument cycle"},
		{`struct A<T,U>{next:Option<A<U,Array<T>>>}`, "growing type argument cycle"},
		{`struct A<T>{next:A<i64>}`, "cannot construct a finite value"},
		{`struct A<T,U>{next:A<U,T>}`, "cannot construct a finite value"},
		{`struct A<T>{next:B<i64>};struct B<U>{next:A<U>}`, "cannot construct a finite value"},
	} {
		t.Run(tc.source, func(t *testing.T) { reject(t, tc.source, tc.want) })
	}
}
