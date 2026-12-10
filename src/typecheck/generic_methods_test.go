package typecheck_test

import "testing"

func TestGenericMethodTypes(t *testing.T){
	for _,tc:=range []struct{source,want string}{
		{`struct Box[T]{value:T}; method[T] Box[T].get(self)->T{self.value}; new Box{value:42}.get()`,"i64"},
		{`struct Box[T]{value:T}; method[T] Box[T].map[U](self,f:fn(T)->U)->Box[U]{new Box[U]{value:f(self.value)}}; new Box{value:42}.map(fn(x){string(x)})`,"Box[String]"},
		{`struct Box[T]{value:T}; method[T] Box[T].map[U](self,f:fn(T)->U)->Box[U]{new Box[U]{value:f(self.value)}}; new Box{value:42}.map[String](fn(x){string(x)})`,"Box[String]"},
		{`struct P{x:i64}; method P.id[T](self,x:T)->T{x}; new P{x:1}.id[Bool](true)`,"Bool"},
		{`struct Box[T]{value:T}; method[T] Box[T].set(mut self,x:T)->Box[T]{self.value=x;self}; new Box{value:42}.set(1)`,"Box[i64]"},
		{`interface Reader{read(self)->i64}; struct Box[T]{value:T}; impl[T] Box[T]:Reader{read(self){42}}; fn read[R:Reader](x:R){x.read()}; read(new Box{value:true})`,"i64"},
		{`interface Reader{read(self)->i64}; struct Box[T]{value:T}; method[T] Box[T].read(self)->i64{42}; impl[T] Box[T]:Reader{}; fn read[R:Reader](x:R){x.read()}; read(new Box{value:"x"})`,"i64"},
	}{
		t.Run(tc.source,func(t *testing.T){checkType(t,tc.source,tc.want)})
	}
}
func TestGenericMethodRejections(t *testing.T){
	for _,tc:=range []struct{source,want string}{
		{`struct Box[T]{value:T}; method[T] Box[T].get(self)->T{self.value}; method Box[i64].get(self){42}`,"duplicate method"},
		{`struct Box[T]{value:T}; method Box[i64].get(self){42}; method[T] Box[T].get(self)->T{self.value}`,"overlapping generic receiver"},
		{`struct Box[T]{value:T}; method[T] Box[Array[T]].get(self){self.value}`,"generic receiver"},
		{`struct Box[T]{value:T}; method Box[T].f[T](self,x:T)->T{x}`,"receiver type parameters"},
		{`struct Box[T]{value:T}; method[T] Box[T].get(self)->T{self.value}; new Box{value:1}.get[i64]()`,"wrong number of method type arguments"},
		{`struct Box[T]{value:T}; method[T] Box[T].f[U](self,x:U)->U{self.f[i64](1)}`,"recursive method calls must preserve"},
		{`interface Reader{read(self)->i64}; struct Box[T]{value:T}; impl[T:Reader] Box[T]:Reader{read(self){self.value.read()}}`,"generic receiver requires unbounded"},
		{`interface Reader{read(self)->i64}; struct Box[T]{value:T}; impl[T] Box[T]:Reader{read(self){self.value}}`,"cannot assign"},
		{`interface Reader{read(self)->i64}; struct Box[T]{value:T}; impl[T] Box[T]:Reader{read(self){42}}; impl Box[i64]:Reader{}`,"duplicate impl"},
	}{
		t.Run(tc.source,func(t *testing.T){reject(t,tc.source,tc.want)})
	}
}
