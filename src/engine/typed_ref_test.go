package engine

import "testing"

func TestRemovedRefFactory(t *testing.T){
	for _,typed:=range []bool{false,true}{
		s:=NewSession(Options{Typed:typed})
		for _,name:=range []string{"ref","read_ref","write_ref"}{
			typedFailureWant(t,s,name+"(1)","identifier not found: "+name)
		}
		typedFailureWant(t,s,`let make=macro(){ref(1)}; make()`,"identifier not found: ref")
		executeTypedWant(t,s,`let ref=fn(x){x}; ref(42)`,"42")
		typedFailureWant(t,s,`(1).read()`,"unknown method read")
		typedFailureWant(t,s,`(1).write(2)`,"unknown method write")
	}
}

func TestOrdinaryRefNameAndReadWriteMethods(t *testing.T){
	s:=NewSession(Options{Typed:true})
	executeTypedWant(t,s,`struct Ref{value:i64}; method Ref.read(self){self.value}; method Ref.write(mut self,x:i64)->Ref{self.value=x;self}; let a=Ref{value:1}; let b=a.write(42); (a.read(),b.read())`,"(1, 42)")
}

func TestRefUnavailableInModule(t *testing.T){
	s:=NewSession(Options{Typed:true,Modules:ModuleOptions{Source:memoryModules{"bad.mk":`let x=ref(1); {"x":x}`}}})
	typedFailureWant(t,s,`import("bad.mk")`,"identifier not found: ref")
}
