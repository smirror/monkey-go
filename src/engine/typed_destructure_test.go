package engine

import (
	"monkey-go/src/types"
	"testing"
)

func TestTypedDestructureStateAcrossSubmissions(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "let (x,y):Tuple<f64,String>=(42,\"text\"); x", "42.0")
	assertSessionBindingType(t, s, "x", types.F64)
	assertSessionBindingType(t, s, "y", types.Text)
	executeTypedWant(t, s, "let read=fn(){x}; let mut (x,y)=(1,true); x+=1; x", "2")
	executeTypedWant(t, s, "read()", "42.0")
	typedFailureWant(t, s, "let (x,y)=(\"bad\",1/0);", "division by zero")
	assertSessionBindingType(t, s, "x", types.I64)
	assertSessionBindingType(t, s, "y", types.Bool)
	executeTypedWant(t, s, "x", "2")
}

func TestTypedDestructurePartialExecutionAndMacros(t *testing.T) {
	s := NewSession(Options{Typed: true})
	typedFailureWant(t, s, "let (x,y)=(40,2); 1/0; let (x,y)=(\"bad\",false);", "division by zero")
	executeTypedWant(t, s, "x+y", "42")
	executeTypedWant(t, s, "let m=macro(v){let (a,b)=v; a+b}; m((40,2))", "42")
	executeTypedWant(t, s, "let (f,_)=(fn<T>(x:T)->T{x},true); f<String>(\"text\")", "text")
}
