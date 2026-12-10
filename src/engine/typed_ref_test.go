package engine

import "testing"

func TestTypedReferenceSharingAndRebinding(t *testing.T) {
	s:=NewSession(Options{Typed:true})
	executeTypedWant(t,s,"let mut r=ref(1); let alias=r; alias.write(42); r.read()","42")
	executeTypedWant(t,s,"r=ref(7); alias.read()","42")
	executeTypedWant(t,s,"r==alias","false")
	executeTypedWant(t,s,"let change=fn(x:Ref[i64])->Unit{x.write(9)}; change(alias); alias.read()","9")
	typedFailureWant(t,s,"alias.write(\"bad\")","cannot assign String to i64")
	executeTypedWant(t,s,"alias.read()","9")
}

func TestTypedNestedReferenceAndRuntimeFailure(t *testing.T){
	s:=NewSession(Options{Typed:true})
	executeTypedWant(t,s,"let r:Ref[f64]=ref(1); let p=(r, true); let alias=p[0]; alias.write(42); r.read()","42.0")
	typedFailureWant(t,s,"r.write(7); 1/0","division by zero")
	executeTypedWant(t,s,"r.read()","7.0")
}

// A Ref stored in a nominal record must retain its identity through
// record copying, and aliases must resolve to the same invariant type.
func TestTypedReferenceWithRecordAndTypeAlias(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "alias Cell = Ref[i64]; struct Holder{cell:Cell};", "()")
	executeTypedWant(t, s, "let h = new Holder{cell:ref(1)}; let other=h; other.cell.write(42); h.cell.read()", "42")
	executeTypedWant(t, s, "h==other", "true")
	executeTypedWant(t, s, "h==new Holder{cell:ref(42)}", "false")
	typedFailureWant(t, s, "h.cell.write(\"bad\")", "cannot assign String to i64")
	typedFailureWant(t, s, "alias Ref = i64;", "duplicate or reserved type name Ref")
	executeTypedWant(t, s, "h.cell.read()", "42")
}

func TestTypedReferenceWithIndexedValueUpdates(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "let r=ref(1); let a=[[r]]; let mut b=a; b[0,0]=ref(9); r.write(42); r.read()", "42")
	executeTypedWant(t, s, "let old=a[0,0]; if (old!=none()){old.read()} else {0}", "42")
	executeTypedWant(t, s, "let current=b[0,0]; if (current!=none()){current.read()} else {0}", "9")
	executeTypedWant(t, s, "let f=fn(x:Option[i64])->Option[i64]{r.write(x?); some(42)}; f(none())", "None")
	executeTypedWant(t, s, "r.read()", "42")
}
