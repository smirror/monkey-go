package engine

import "testing"

func TestGenericMethodsAcrossSubmissions(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, `struct Box<T>{value:T}; method<T> Box<T>.get(self)->T{self.value}; method<T> Box<T>.map<U>(self,f:fn(T)->U)->Box<U>{Box<U>{value:f(self.value)}}; let a=Box{value:42}; (a.get(),a.map(fn(x){string(x)}).value)`, "(42, 42)")
	executeTypedWant(t, s, `(a.map<String>(fn(x){string(x)}).get(),Box{value:true}.map(fn(x){if(x){42}else{0}}).get())`, "(42, 42)")
	executeTypedWant(t, s, `method<T> Box<T>.set(mut self,x:T)->Box<T>{self.value=x;self}; (a.set(7).get(),a.get())`, "(7, 42)")
	executeTypedWant(t, s, `method Box<i64>.pair<U>(self,x:U)->Tuple<i64,U>{(self.value,x)}; a.pair<Bool>(true)`, "(42, true)")
	executeTypedWant(t, s, `method<T> Box<T>.repeat(self,n:i64)->T{if(n==0){self.value}else{self.repeat(n-1)}}; Box{value:"ok"}.repeat(3)`, "ok")
	executeTypedWant(t, s, `fn transform<T>(x:Box<T>)->Box<T>{x.map<T>(fn(v:T){v})}; transform(a).get()`, "42")
}
func TestGenericImplExecution(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, `interface Reader{read(self)->i64}; struct Box<T>{value:T}; impl<T> Box<T>:Reader{read(self){42}}; fn read<R:Reader>(x:R){x.read()}; (read(Box{value:true}),read(Box{value:"x"}))`, "(42, 42)")
	executeTypedWant(t, s, `Box{value:1}.read()`, "42")
	typedFailureWant(t, s, `impl Box<i64>:Reader{}`, "duplicate impl")
}
func TestGenericMethodsAndImplAcrossModules(t *testing.T) {
	files := memoryModules{
		"lib.mk": `interface Reader{read(self)->i64}; struct Box<T>{value:T}; method<T> Box<T>.map<U>(self,f:fn(T)->U)->Box<U>{Box<U>{value:f(self.value)}}; impl<T> Box<T>:Reader{read(self){42}}; fn make<T>(x:T)->Box<T>{Box<T>{value:x}}; {"Box":Box,"Reader":Reader,"make":make}`,
	}
	s := NewSession(Options{Typed: true, Modules: ModuleOptions{Source: files}})
	executeTypedWant(t, s, `import lib as lib; fn read<R:lib.Reader>(x:R){x.read()}; let b=lib.make(42); (b.map<String>(fn(x){string(x)}).value,read(lib.make(true)))`, "(42, 42)")
}
