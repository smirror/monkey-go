package typecheck_test

import "testing"

func TestGenericTransparentAliases(t *testing.T) {
	for _,tc:=range []struct{source,want string}{
		{`alias StringMap<T>=HashMap<String,T>; let users:StringMap<i64>={"alice":42}; users`,"HashMap<String,i64>"},
		{`alias Pair<A,B>=Tuple<A,B>; alias Both<T>=Pair<T,T>; fn dup<T>(x:T)->Both<T>{(x,x)}; dup(42)`,"Tuple<i64,i64>"},
		{`alias Callback<T>=fn(lazy T)->T; let f:Callback<i64>=fn(lazy x:i64)->i64{x}; f(42)`,"i64"},
		{`alias X<T>=T; alias F=X<fn(lazy i64)->i64>; let f:F=fn(lazy x:i64){x}; f(42)`,"i64"},
		{`struct Box<T>{value:T}; alias Wrapped<T>=Box<T>; let x:Wrapped<i64>=Box{value:42}; x.value`,"i64"},
		{`struct Node<T>{next:Link<T>,value:T}; alias Link<T>=Option<Node<T>>; Node{next:none(),value:42}`,"Node<i64>"},
	}{t.Run(tc.source,func(t *testing.T){checkType(t,tc.source,tc.want)})}
}

func TestGenericAliasRejections(t *testing.T) {
	for _,tc:=range []struct{source,want string}{
		{`alias A<T>=Array<T>; let a:A=[];`,"invalid type arguments"},
		{`alias A<T>=Array<T>; let a:A<i64,Bool>=[];`,"invalid type arguments"},
		{`alias A<T>=A<Array<T>>`,"unknown or unsupported type"},
		{`struct N{x:First<i64>}; alias First<T>=Second<T>; alias Second<T>=First<T>`,"cyclic transparent alias dependency"},
		{`alias A<T>=T; alias A=i64`,"duplicate or reserved type name"},
		{`alias A<T>=T; fn f<A>(x:A)->A{x}`,"invalid or reserved type parameter name"},
		{`alias A<T:Reader>=T`,"cannot have interface bounds"},
		{`alias Bad<T>=HashMap<T,String>`,"HashMap key type must be hashable"},
		{`alias A<T>=Array<T>; let a:A<i64>=["bad"]`,"cannot assign"},
	}{t.Run(tc.source,func(t *testing.T){reject(t,tc.source,tc.want)})}
}

func TestAliasExpansionBudget(t *testing.T) {
	reject(t,`alias Pair<T>=Tuple<T,T>; alias P1<T>=Pair<Pair<T>>; alias P2<T>=P1<P1<T>>; alias P3<T>=P2<P2<T>>; alias P4<T>=P3<P3<T>>`,"generic alias expansion exceeds")
}

func TestGenericAliasAssociatedTyping(t *testing.T){
	for _,tc:=range []struct{source,want string}{
		{`struct P<A,B>{a:A,b:B}; impl P { of(a:A,b:B)->P<A,B>{P<A,B>{a:a,b:b}} }; alias Flip<A,B>=P<B,A>; Flip<Bool,i64>.of(42,true)`,"P<i64,Bool>"},
		{`struct P<T>{a:T}; impl P { const N=42; }; alias Wrap<T>=P<T>; const n=Wrap<Bool>.N+1; n`,"i64"},
		{`struct P<T>{a:T}; impl P { of(a:T)->P<T>{P<T>{a:a}} }; alias Wrap<T>=P<T>; let f=Wrap<i64>.of; f(42).a`,"i64"},
	}{t.Run(tc.source,func(t *testing.T){checkType(t,tc.source,tc.want)})}
}
func TestGenericAliasAssociatedArity(t *testing.T){
	prefix:=`struct P<T>{a:T}; impl P { of(a:T)->P<T>{P<T>{a:a}} }; alias Wrap<T>=P<T>; `
	reject(t,prefix+"Wrap.of(42)","invalid type arguments")
	reject(t,prefix+"Wrap<i64,Bool>.of(42)","invalid type arguments")
}

func TestAliasAssociatedModuleTyping(t *testing.T){
	// The source grant is exercised in engine tests. Here cover additional
	// local descriptor paths directly in the typecheck package.
	checkType(t,`struct P<A,B>{a:A,b:B}; impl P{of(a:A,b:B)->P<A,B>{P<A,B>{a:a,b:b}}}; alias Fixed<T>=P<T,i64>; Fixed<Bool>.of(true,42).b`,"i64")
	checkType(t,`struct P<T>{x:T};impl P{const N=42;};alias A<T>=P<T>;alias B<T>=A<T>;const n=B<Bool>.N;n`,"i64")
	reject(t,`alias A<T>=Array<T>; A<i64>.missing`,"")
	reject(t,`alias A<T>=T; A<i64>.missing`,"")
}
