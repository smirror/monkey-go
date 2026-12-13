package typecheck_test

import "testing"

func TestPartialReceiverMethods(t *testing.T){
	checkType(t,`struct Pair[A,B]{first:A,second:B};method[T] Pair[String,T].get(self)->T{self.second};new Pair{first:"x",second:42}.get()`,"i64")
	checkType(t,`struct Pair[A,B]{first:A,second:B};method[T,U] Pair[U,T].get(self)->T{self.second};new Pair{first:"x",second:42}.get()`,"i64")
	checkType(t,`interface Reader{read(self)->i64};struct Pair[A,B]{first:A,second:B};impl[T] Pair[i64,T]:Reader{read(self){self.first}};fn f[R:Reader](x:R){x.read()};f(new Pair{first:42,second:true})`,"i64")
	reject(t,`struct Pair[A,B]{first:A,second:B};method[T] Pair[String,T].get(self)->T{self.second};new Pair{first:1,second:42}.get()`,"unknown field")
	reject(t,`struct Pair[A,B]{first:A,second:B};method[T] Pair[T,T].get(self)->T{self.second}`,"generic receiver")
	reject(t,`struct Pair[A,B]{first:A,second:B};method[T,U] Pair[String,T].get(self)->T{self.second}`,"generic receiver")
	reject(t,`struct Pair[A,B]{first:A,second:B};method[T] Pair[String,T].get(self)->T{self.second};method[T] Pair[i64,T].get(self)->T{self.second}`,"overlapping generic receiver")
}
