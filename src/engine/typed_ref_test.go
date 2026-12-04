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

// A Ref stored in a nominal record must retain its identity through
// record copying, and aliases must resolve to the same invariant type.
func TestTypedReferenceWithRecordAndTypeAlias(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "type Cell = Ref[i64]; struct Holder{cell:Cell};", "()")
	executeTypedWant(t, s, "let h = new Holder{cell:ref(1)}; let other=h; write_ref(other.cell,42); read_ref(h.cell)", "42")
	executeTypedWant(t, s, "h==other", "true")
	executeTypedWant(t, s, "h==new Holder{cell:ref(42)}", "false")
	typedFailureWant(t, s, "write_ref(h.cell,\"bad\")", "cannot assign String to i64")
	typedFailureWant(t, s, "type Ref = i64;", "duplicate or reserved type name Ref")
	executeTypedWant(t, s, "read_ref(h.cell)", "42")
}

func TestTypedReferenceWithIndexedValueUpdates(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "let r=ref(1); let a=[[r]]; let mut b=a; b[0,0]=ref(9); write_ref(r,42); read_ref(r)", "42")
	executeTypedWant(t, s, "let old=a[0,0]; if (old!=none()){read_ref(old)} else {0}", "42")
	executeTypedWant(t, s, "let current=b[0,0]; if (current!=none()){read_ref(current)} else {0}", "9")
	executeTypedWant(t, s, "let f=fn(x:Option[i64])->Option[i64]{write_ref(r,x?); some(42)}; f(none())", "None")
	executeTypedWant(t, s, "read_ref(r)", "42")
}
