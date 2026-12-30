package typecheck_test

import "testing"

func TestNestedReceiverPatterns(t *testing.T) {
	checkType(t, `struct Box<T>{value:T};method<T> Box<Array<T>>.count(self)->i64{self.value.len()};Box{value:[1,2]}.count()`, "i64")
	checkType(t, `struct Box<T>{value:T};method<T> Box<Array<T>>.size(self)->i64{self.value.len()};method<T> Box<Option<T>>.size(self)->i64{42};Box{value:some(true)}.size()`, "i64")
	checkType(t, `struct P<A,B>{first:A,second:B};struct Box<T>{value:T};method<T> Box<P<String,T>>.get(self)->T{self.value.second};Box{value:P{first:"x",second:42}}.get()`, "i64")
	reject(t, `struct Box<T>{value:T};method<T> Box<Array<T>>.size(self)->i64{1};method Box<Array<i64>>.size(self)->i64{2}`, "duplicate method")
	reject(t, `struct Box<T>{value:T};method<T> Box<Array<T>>.size(self)->i64{1};method<T> Box<T>.size(self)->i64{2}`, "overlapping generic receiver")
	checkType(t, `struct Box<T>{value:T};method<T> Box<Tuple<T,T>>.size(self)->i64{1};Box{value:(true,false)}.size()`, "i64")
	reject(t, `struct Box<T>{value:T};method<T> Box<Tuple<T,T>>.size(self)->i64{1};Box{value:(true,2)}.size()`, "unknown field")
	reject(t, `struct Box<T>{value:T};method<T> Box<fn(T)->T>.size(self)->i64{1}`, "generic receiver")
}
