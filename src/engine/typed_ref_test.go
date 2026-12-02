package engine

import "testing"

func TestTypedReferenceSharingAndRebinding(t *testing.T) {
	s:=NewSession(Options{Typed:true})
	executeTypedWant(t,s,"let mut r=ref(1); let alias=r; write_ref(alias,42); read_ref(r)","42")
	executeTypedWant(t,s,"r=ref(7); read_ref(alias)","42")
	executeTypedWant(t,s,"r==alias","false")
	executeTypedWant(t,s,"let change=fn(x:Ref[i64])->Unit{write_ref(x,9)}; change(alias); read_ref(alias)","9")
	typedFailureWant(t,s,"write_ref(alias,\"bad\")","cannot assign String to i64")
	executeTypedWant(t,s,"read_ref(alias)","9")
}

func TestTypedNestedReferenceAndRuntimeFailure(t *testing.T){
	s:=NewSession(Options{Typed:true})
	executeTypedWant(t,s,"let r:Ref[f64]=ref(1); let p=(r, true); let alias=p[0]; write_ref(alias,42); read_ref(r)","42.0")
	typedFailureWant(t,s,"write_ref(r,7); 1/0","division by zero")
	executeTypedWant(t,s,"read_ref(r)","7.0")
}
