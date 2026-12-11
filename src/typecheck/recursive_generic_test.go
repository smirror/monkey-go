package typecheck_test

import "testing"

func TestRegularRecursiveGenericTypes(t *testing.T){
	for _,tc:=range []struct{source,want string}{
		{`enum List[T]{Nil,Cons(T,List[T])}; List.Cons(42,List[i64].Nil)`,"List[i64]"},
		{`struct Node[T]{value:T,next:Option[Node[T]]}; new Node{value:42,next:none()}`,"Node[i64]"},
		{`struct A[T]{b:B[T]}; struct B[U]{a:Option[A[U]]}; new A[i64]{b:new B{a:none()}}`,"A[i64]"},
		{`struct A[T]{b:B[String]}; struct B[U]{value:U}; new A[i64]{b:new B{value:"x"}}.b.value`,"String"},
		{`enum A[T]{End(T),Next(B[T])}; enum B[U]{Next(A[U])}; B.Next(A.End(42))`,"B[i64]"},
		{`struct Box[T]{value:T}; struct Node[T]{value:T,next:Box[Option[Node[T]]]}; new Node{value:42,next:new Box{value:none()}}`,"Node[i64]"},
		{`enum List[T]{Nil,Cons(T,List[T])}; fn length[T](xs:List[T])->i64{match xs{List[T].Nil=>0,List[T].Cons(_,tail)=>1+length(tail)}}; length(List.Cons(true,List[Bool].Nil))`,"i64"},
		{`enum List[T]{Nil,Cons(T,List[T])}; method[T] List[T].length(self)->i64{match self{List[T].Nil=>0,List[T].Cons(_,tail)=>1+tail.length()}}; List.Cons(1,List[i64].Nil).length()`,"i64"},
	}{
		t.Run(tc.source,func(t *testing.T){checkType(t,tc.source,tc.want)})
	}
}
func TestRegularRecursiveGenericRejections(t *testing.T){
	for _,tc:=range []struct{source,want string}{
		{`struct Bad[T]{next:Bad[T]}`,"cannot construct a finite value"},
		{`enum Bad[T]{Next(Bad[T])}`,"cannot construct a finite value"},
		{`struct A[T]{b:B[T]}; struct B[U]{a:A[U]}`,"cannot construct a finite value"},
		{`struct Box[T]{value:T}; struct Bad[T]{next:Box[Bad[T]]}`,"cannot construct a finite value"},
		{`struct Node[T]{next:Ref[Node[T]]}`,"cannot construct a finite value"},
		{`struct Node[T]{next:Option[Node[Array[T]]]}`,"must preserve the current type arguments"},
		{`struct A[T]{b:B[T]}; struct B[U]{a:Option[A[Array[U]]]}`,"must preserve the current type arguments"},
		{`struct A[T,U]{next:Option[A[U,T]]}`,"must preserve the current type arguments"},
		{`enum List[T]{Nil,Cons(T,List[T])}; fn f[T](xs:List[T]){match xs{List[T].Nil=>0}}`,"non-exhaustive match"},
		{`enum List[T]{Nil,Cons(T,List[T])}; let a:List[String]=List[i64].Nil`,"cannot assign"},
	}{
		t.Run(tc.source,func(t *testing.T){reject(t,tc.source,tc.want)})
	}
}
