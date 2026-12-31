package typecheck_test

import "testing"

func TestPartialReceiverMethods(t *testing.T) {
	checkType(t, `struct Pair<A,B>{first:A,second:B};method<T> Pair<String,T>.get(self)->T{self.second};Pair{first:"x",second:42}.get()`, "i64")
	checkType(t, `struct Pair<A,B>{first:A,second:B};method<T,U> Pair<U,T>.get(self)->T{self.second};Pair{first:"x",second:42}.get()`, "i64")
	checkType(t, `interface Reader{read(self)->i64};struct Pair<A,B>{first:A,second:B};impl<T> Pair<i64,T>:Reader{read(self){self.first}};fn f<R:Reader>(x:R){x.read()};f(Pair{first:42,second:true})`, "i64")
	reject(t, `struct Pair<A,B>{first:A,second:B};method<T> Pair<String,T>.get(self)->T{self.second};Pair{first:1,second:42}.get()`, "unknown field")
	checkType(t, `struct Pair<A,B>{first:A,second:B};method<T> Pair<T,T>.get(self)->T{self.second};Pair{first:1,second:42}.get()`, "i64")
	reject(t, `struct Pair<A,B>{first:A,second:B};method<T,U> Pair<String,T>.get(self)->T{self.second}`, "generic receiver")
	checkType(t, `struct Pair<A,B>{first:A,second:B};method<T> Pair<String,T>.get(self)->T{self.second};method<T> Pair<i64,T>.get(self)->T{self.second};Pair{first:1,second:true}.get()`, "Bool")
	reject(t, `struct Pair<A,B>{first:A,second:B};method<T> Pair<String,T>.get(self)->T{self.second};method<T> Pair<T,i64>.get(self)->T{self.first}`, "overlapping generic receiver")
	reject(t, `struct Pair<A,B>{first:A,second:B};method<T> Pair<String,T>.get(self)->T{self.second};method<U> Pair<String,U>.get(self)->U{self.second}`, "overlapping generic receiver")
	checkType(t, `struct Pair<A,B>{first:A,second:B};method<T> Pair<String,T>.get(self)->T{self.second};method Pair<i64,Bool>.get(self)->i64{self.first};Pair{first:1,second:true}.get()`, "i64")
	checkType(t, `interface Reader{read(self)->i64};struct Pair<A,B>{first:A,second:B};impl<T> Pair<i64,T>:Reader{read(self){self.first}};impl<T> Pair<String,T>:Reader{read(self){42}};fn f<R:Reader>(x:R){x.read()};f(Pair{first:"x",second:true})`, "i64")
	reject(t, `interface Reader{read(self)->i64};struct Pair<A,B>{first:A,second:B};impl<T> Pair<i64,T>:Reader{read(self){self.first}};impl<T> Pair<T,Bool>:Reader{read(self){42}}`, "duplicate impl")
}
func TestRepeatedReceiverParameters(t *testing.T) {
	const pair = `struct Pair<A,B>{a:A,b:B};`
	const same = `method<T> Pair<T,T>.get(self)->T{self.a};`
	checkType(t, pair+same+`method Pair<i64,Bool>.get(self)->Bool{self.b};Pair{a:42,b:true}.get()`, "Bool")
	checkType(t, pair+same+`method<T> Pair<Array<T>,T>.get(self)->T{self.b};Pair{a:[1],b:42}.get()`, "i64")
	reject(t, pair+same+`Pair{a:1,b:true}.get()`, "unknown field")
	reject(t, pair+same+`method<U> Pair<U,U>.get(self)->U{self.b}`, "overlapping generic receiver")
	reject(t, pair+same+`method<U> Pair<U,Bool>.get(self)->Bool{self.b}`, "overlapping generic receiver")
	reject(t, pair+same+`fn get<A,B>(p:Pair<A,B>){p.get()}`, "unknown field")
	reject(t, pair+`interface R{read(self)->i64};impl<T> Pair<T,T>:R{read(self){1}};impl Pair<Bool,Bool>:R{read(self){2}}`, "duplicate impl")
}
