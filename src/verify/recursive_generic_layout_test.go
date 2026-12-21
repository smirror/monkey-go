package verify_test

import (
	"monkey-go/src/verify"
	"testing"
)

func TestRecursiveLayouts(t *testing.T) {
	for _, tc := range []struct {
		source string
		want   verify.Status
	}{
		{`enum List{Nil,Cons(i64,List)};type Wrapped=List;fn f(xs:Wrapped){Wrapped(List(xs))==xs}`, verify.Verified},
		{`enum List<T>{Nil,Cons(T,List<T>)};fn f(xs:List<i64>){xs==xs}`, verify.Verified},
		{`enum List{Nil,Cons(u8,List)};fn f(xs:List){match xs{List.Nil=>true,List.Cons(n,_)=>n<=255}}`, verify.Verified},
		{`enum List{Nil,Cons(u8,List)};fn f(xs:List){match xs{List.Nil=>true,List.Cons(n,_)=>n<255}}`, verify.Failed},
		{`enum List{Nil,Cons(f64,List)};fn f(){List.Cons(0.0,List.Nil)==List.Cons(-0.0,List.Nil)}`, verify.Verified},
		{`enum List{Nil,Cons(i64,List)};fn f(){List.Cons(2,List.Nil)!=List.Cons(1,List.Nil)}`, verify.Verified},
		{`enum List{Nil,Cons(i64,List)};fn f(xs:Array<List>){xs==xs}`, verify.Verified},
		{`enum A{End,Next(B)};struct B{a:A};fn f(x:A){x==x}`, verify.Verified},
	} {
		t.Run(tc.source, func(t *testing.T) {
			q := build(t, tc.source, verify.Options{Function: "f", Prove: true})
			checkQuery(t, q, tc.want)
		})
	}
}
