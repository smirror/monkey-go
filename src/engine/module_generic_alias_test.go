package engine

import "testing"

func TestPublicGenericAliases(t *testing.T){
	files:=memoryModules{
		"lib.mk":`alias Pair[T]=(T,T); alias Volume[T]=Tensor[T,3]; struct Box[T]{value:T}; alias Wrapped[T]=Box[T]; alias Hidden[T]=[T]; {"Pair":Pair,"Volume":Volume,"Wrapped":Wrapped,"Box":Box}`,
		"other.mk":`let lib=import("lib.mk"); alias Doubled[T]=lib.Pair[T]; alias Closed=lib.Wrapped[i64]; {"Doubled":Doubled,"Closed":Closed}`,
	}
	s:=NewSession(Options{Typed:true,Modules:ModuleOptions{Source:files}})
	executeTypedWant(t,s,`let lib=import("lib.mk"); let pair:lib.Pair[i64]=(20,22); pair[0]+pair[1]`,"42")
	executeTypedWant(t,s,`fn dup[T](x:T)->lib.Pair[T]{(x,x)}; dup(true)`,"(true, true)")
	executeTypedWant(t,s,`let x:lib.Wrapped[i64]=lib.Box{value:42}; x.value`,"42")
	executeTypedWant(t,s,`lib.Wrapped[i64]{value:42}.value`,"42")
	executeTypedWant(t,s,`let v:lib.Volume[i64]=Tensor.zeros[i64]([1,2,3]); v.shape()`,"[1, 2, 3]")
	executeTypedWant(t,s,`let other=import("other.mk"); let p:other.Doubled[i64]=(1,2); let b:other.Closed=lib.Box{value:42}; (p,b.value)`,"((1, 2), 42)")
	typedFailureWant(t,s,`let bad:lib.Pair=(1,2)`,"invalid type arguments")
	typedFailureWant(t,s,`let bad:lib.Pair[i64,Bool]=(1,2)`,"invalid type arguments")
	typedFailureWant(t,s,`let bad:lib.Hidden[i64]=[1]`,"has no exported type")
	typedFailureWant(t,s,`let bad:lib.Pair[Bool]=(1,2)`,"cannot assign")
	executeTypedWant(t,s,`let final:lib.Pair[i64]=(40,2); final[0]+final[1]`,"42")
}
