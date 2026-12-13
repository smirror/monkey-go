package typecheck_test

import "testing"

func TestRecursiveNominalDeclarations(t *testing.T){
	for _,tc:=range []struct{source,want string}{
		{`enum List{Nil,Cons(i64,List)}; List.Cons(1,List.Nil)`,"List"},
		{`struct Node{value:i64,next:Option[Node]}; new Node{value:1,next:none()}`,"Node"},
		{`struct Tree{children:Array[Tree]}; new Tree{children:[]}`,"Tree"},
		{`struct A{b:B}; struct B{a:Option[A]}; new A{b:new B{a:none()}}`,"A"},
		{`struct A{b:B}; struct B{n:i64}; new A{b:new B{n:42}}.b.n`,"i64"},
		{`struct A{b:B}; let n=42; struct B{x:i64}; new A{b:new B{x:n}}.b.x`,"i64"},
		{`struct A{b:Later}; alias Later=B; struct B{a:Option[A]}; new A{b:new B{a:none()}}`,"A"},
		{`struct A{b:B}; let v=new B{x:42}; struct B{x:i64}; v.x`,"i64"},
		{`enum A{End,Next(B)}; enum B{Next(A)}; B.Next(A.End)`,"B"},
		{`struct Box[T]{value:T}; struct Node{next:Box[Option[Node]]}; new Node{next:new Box{value:none()}}`,"Node"},
		{`enum List{Nil,Cons(i64,List)}; fn sum(xs:List)->i64{match xs{List.Nil=>0,List.Cons(n,rest)=>n+sum(rest)}}; sum(List.Cons(1,List.Nil))`,"i64"},
		{`enum List{Nil,Cons(i64,List)}; fn length(xs:List)->i64{match xs{List.Nil=>0,List.Cons(_,List.Nil)=>1,List.Cons(_,List.Cons(_,tail))=>2+length(tail)}}; length(List.Nil)`,"i64"},
		{`struct Node{next:Option[Ref[Node]]}; let r=ref(new Node{next:none()}); r.write(new Node{next:some(r)}); r.read()`,"Node"},
	}{
		t.Run(tc.source,func(t *testing.T){checkType(t,tc.source,tc.want)})
	}
}
func TestRecursiveNominalRejections(t *testing.T){
	for _,tc:=range []struct{source,want string}{
		{`struct Bad{next:Bad}`,"cannot construct a finite value"},
		{`struct A{b:B}; struct B{a:A}`,"cannot construct a finite value"},
		{`enum A{Next(B)}; enum B{Next(A)}`,"cannot construct a finite value"},
		{`struct Bad{next:Ref[Bad]}`,"cannot construct a finite value"},
		{`struct Bad{next:Option[Bad],impossible:Never}`,"cannot construct a finite value"},

		{`struct Node[T]{next:Option[Node[Array[T]]]}`,"recursive generic nominal types"},
		{`enum List{Nil,Cons(i64,List)}; fn f(xs:List){match xs{List.Nil=>0}}`,"non-exhaustive match"},
		{`enum List{Nil,Cons(i64,List)}; fn f(xs:List){match xs{List.Nil=>0,List.Cons(_,List.Nil)=>1}}`,"non-exhaustive match"},
		{`enum List{Nil,Cons(i64,List)}; fn f(xs:List){match xs{List.Nil=>0,List.Cons(_,_)=>1,List.Cons(_,List.Nil)=>2}}`,"unreachable or incompatible"},
	}{
		t.Run(tc.source,func(t *testing.T){reject(t,tc.source,tc.want)})
	}
}
