package typecheck_test

import "testing"

func TestForwardCompositeAliasDependencies(t *testing.T){
	for _,tc:=range []struct{source,want string}{
		{`struct A{next:Links}; alias Links=Array[Option[B]]; struct B{parent:Option[A]}; new A{next:[]}`,"A"},
		{`alias Tail=Links; struct Node{next:Tail}; alias Links=Option[Node]; new Node{next:none()}`,"Node"},
		{`struct A{next:Tail}; alias Tail=Option[A]; new A{next:none()}`,"A"},
		{`struct Box[T]{value:T}; alias Items=Array[Box[i64]]; let a:Items=[]; a`,"Array[Box[i64]]"},
		{`struct A{f:Callback}; alias Callback=fn(lazy i64)->i64; new A{f:fn(lazy x:i64)->i64{x}}`,"A"},
	}{t.Run(tc.source,func(t *testing.T){checkType(t,tc.source,tc.want)})}
}

func TestForwardAliasRejections(t *testing.T){
	reject(t,`struct A{next:X}; alias X=Option[Y]; alias Y=Array[X]`,"cyclic transparent alias dependency")
	reject(t,`struct A{next:X}; alias X=A`,"cannot construct a finite value")
	reject(t,`struct A{next:X}; alias X=Option[Missing]`,"unknown or unsupported type")
	reject(t,`struct A{next:B}; type Barrier=i64; struct B{x:i64}`,"unknown or unsupported type")
}
