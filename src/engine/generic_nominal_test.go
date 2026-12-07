package engine

import "testing"

func TestGenericNominalExecutionAcrossSubmissions(t *testing.T) {
	s:=NewSession(Options{Typed:true})
	executeTypedWant(t,s,"struct Box[T]{value:T}; enum Choice[T]{Empty,Value(T)}; fn get[T](x:Box[T]){x.value}; ()","()")
	executeTypedWant(t,s,"(get(new Box{value:42}),get(new Box{value:\"text\"}))","(42, text)")
	executeTypedWant(t,s,"let a=new Box{value:1}; let mut b=a; b.value=42; (a.value,b.value)","(1, 42)")
	executeTypedWant(t,s,"struct Marker[T]{}; (new Marker[i64]{}==new Marker[i64]{},new Marker[i64]{}==new Marker[String]{})","(true, false)")
	executeTypedWant(t,s,"(Choice[i64].Empty==Choice[i64].Empty, Choice[i64].Empty==Choice[String].Empty)","(true, false)")
	executeTypedWant(t,s,"let c:Choice[i64]=Choice.Value(42); match c{Choice[i64].Empty=>0,Choice[i64].Value(v)=>v}","42")
	executeTypedWant(t,s,"let flag=true; let c=if(flag){Choice[i64].Empty}else{Choice[String].Empty}; match c{Choice[String].Empty=>1,Choice[String].Value(_)=>2,Choice[i64].Empty=>42,Choice[i64].Value(_)=>3}","42")
	typedFailureWant(t,s,"fn make[T](x:T)->Box[T]{new Box[T]{value:x}}","requires a concrete runtime type")
	executeTypedWant(t,s,"get(new Box{value:42})","42")
}

func TestGenericNominalConcreteMethods(t *testing.T) {
	s:=NewSession(Options{Typed:true})
	executeTypedWant(t,s,"struct Box[T]{value:T}; method Box[i64].get(self){self.value}; method Box[String].get(self){self.value.len()}; (new Box{value:42}.get(),new Box{value:\"abc\"}.get())","(42, 3)")
	executeTypedWant(t,s,"interface Reader{method read()->i64}; impl Box[i64]: Reader {method read(self){self.value}}; impl Box[String]: Reader {method read(self){self.value.len()}}; fn read[T:Reader](x:T){x.read()}; (read(new Box{value:42}),read(new Box{value:\"abc\"}))","(42, 3)")
	typedFailureWant(t,s,"read(new Box{value:true})","missing explicit impl")
}
