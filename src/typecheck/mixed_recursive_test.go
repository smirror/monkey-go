package typecheck_test

import "testing"

func TestMixedRecursiveTypes(t *testing.T){
	for _,tc:=range []struct{source,want string}{
		{`struct Root{child:Option[Branch[i64]]};struct Branch[T]{value:T,parent:Option[Root]};new Root{child:some(new Branch{value:42,parent:none()})}`,"Root"},
		{`struct Branch[T]{value:T,parent:Option[Root]};struct Root{child:Branch[i64]};new Root{child:new Branch{value:42,parent:none()}}.child.value`,"i64"},
		{`enum Root{End,Next(Branch[i64])};enum Branch[T]{End(T),Back(Root)};Root.Next(Branch.End(42))`,"Root"},
		{`struct A{b:B[String]};struct B[T]{c:C[T]};struct C[U]{parent:Option[A],value:U};new A{b:new B{c:new C{parent:none(),value:"x"}}}.b.c.value`,"String"},
		{`struct Root{children:Array[Branch[i64]]};struct Branch[T]{parent:Root,value:T};new Root{children:[]}`,"Root"},
		{`struct Box[T]{value:T};struct Root{child:Box[Option[Root]]};new Root{child:new Box{value:none()}}`,"Root"},
		{`struct Root{child:Branch[i64]};let barrier=42;alias Number=i64;struct Branch[T]{value:T,parent:Option[Root]};new Root{child:new Branch[Number]{value:barrier,parent:none()}}.child.value`,"i64"},
	}{
		t.Run(tc.source,func(t *testing.T){checkType(t,tc.source,tc.want)})
	}
}
func TestMixedRecursiveTypeRejections(t *testing.T){
	for _,tc:=range []struct{source,want string}{
		{`struct Root{child:Branch[i64]};struct Branch[T]{parent:Root}`,"cannot construct a finite value"},
		{`struct Root{child:Branch[Never]};struct Branch[T]{value:T,parent:Option[Root]}`,"cannot construct a finite value"},
		{`struct Root{child:Ref[Branch[i64]]};struct Branch[T]{parent:Root}`,"cannot construct a finite value"},
		{`struct Root{child:Branch[i64]};struct Branch[T]{parent:Root,next:Option[Branch[Array[T]]]}`,"growing type argument cycle"},
		{`struct Root{child:Branch[i64]};type Barrier=i64;struct Branch[T]{value:T}`,"unknown or unsupported type"},
		{`struct Root{child:Branch[i64]};let barrier=0;struct Branch[T]{parent:Root}`,"cannot construct a finite value"},
		{`struct A{x:i64};struct A[T]{x:T}`,"duplicate or reserved type name"},
		{`struct Box[Later]{value:Later};struct Later{x:i64}`,"cannot shadow a declared type"},
		{`struct A{b:B};struct B[T]{value:T}`,"invalid type arguments"},
	}{
		t.Run(tc.source,func(t *testing.T){reject(t,tc.source,tc.want)})
	}
}
