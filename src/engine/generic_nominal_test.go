package engine

import "testing"

func TestGenericNominalExecutionAcrossSubmissions(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "struct Box<T>{value:T}; enum Choice<T>{Empty,Value(T)}; fn get<T>(x:Box<T>){x.value}; ()", "()")
	executeTypedWant(t, s, "(get(Box{value:42}),get(Box{value:\"text\"}))", "(42, text)")
	executeTypedWant(t, s, "let a=Box{value:1}; let mut b=a; b.value=42; (a.value,b.value)", "(1, 42)")
	executeTypedWant(t, s, "struct Marker<T>{}; (Marker<i64>{}==Marker<i64>{},Marker<i64>{}==Marker<String>{})", "(true, false)")
	executeTypedWant(t, s, "(Choice<i64>.Empty==Choice<i64>.Empty, Choice<i64>.Empty==Choice<String>.Empty)", "(true, false)")
	executeTypedWant(t, s, "let c:Choice<i64>=Choice.Value(42); match c{Choice<i64>.Empty=>0,Choice<i64>.Value(v)=>v}", "42")
	executeTypedWant(t, s, "let flag=true; let c=if(flag){Choice<i64>.Empty}else{Choice<String>.Empty}; match c{Choice<String>.Empty=>1,Choice<String>.Value(_)=>2,Choice<i64>.Empty=>42,Choice<i64>.Value(_)=>3}", "42")
	executeTypedWant(t, s, "fn make<T>(x:T)->Box<T>{Box<T>{value:x}}; make(42).value", "42")
	executeTypedWant(t, s, "get(Box{value:42})", "42")
}

func TestGenericNominalConcreteMethods(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "struct Box<T>{value:T}; method Box<i64>.get(self){self.value}; method Box<String>.get(self){self.value.len()}; (Box{value:42}.get(),Box{value:\"abc\"}.get())", "(42, 3)")
	executeTypedWant(t, s, "interface Reader{read(self)->i64}; impl Box<i64>: Reader {read(self){self.value}}; impl Box<String>: Reader {read(self){self.value.len()}}; fn read<T:Reader>(x:T){x.read()}; (read(Box{value:42}),read(Box{value:\"abc\"}))", "(42, 3)")
	typedFailureWant(t, s, "read(Box{value:true})", "missing explicit impl")
}
