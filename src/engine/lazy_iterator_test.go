package engine

import "testing"

func TestReusableLazyIterator(t *testing.T) {
	for _, typed := range []bool{false, true} {
		s := NewSession(Options{Typed: typed})
		executeTypedWant(t, s, "let mut n=0; let it=[1,2,3].iter().map(fn(x){n+=1;x*2}); n", "0")
		executeTypedWant(t, s, "(it.collect(),it.collect(),n)", "([2, 4, 6], [2, 4, 6], 6)")
		executeTypedWant(t, s, "let copy=it; (copy.take(1).collect(),n)", "([2], 7)")
		executeTypedWant(t, s, "range(1000000).iter().map(fn(x){x*2}).filter(fn(x){x>2}).take(3).collect()", "[4, 6, 8]")
		executeTypedWant(t, s, "let mut a=[1,2]; let snapshot=a.iter(); a[0]=99; snapshot.collect()", "[1, 2]")
		executeTypedWant(t, s, "let mut total=0; for v in it {total+=v;break}; total", "2")
		typedFailureWant(t, s, "[1].iter().map(fn(x){x/0}).collect()", "division by zero")
		typedFailureWant(t, s, "for x in [1].iter().map(fn(x){x/0}) {}", "division by zero")
	}
}
