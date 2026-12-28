package conformance

import (
	"reflect"
	"testing"
)

func TestCheckedCallOperandOrder(t *testing.T) {
	const trace = `let mut trace=0;fn mark(x:i64){trace=trace*10+x;x};`
	checkValue(t, trace+`struct P{x:i64};method P.get<T>(self,v:T)->T{mark(3);v}
		fn source(){P{x:mark(1)}}
		(source().get<i64>(mark(2)),trace,source().get(mark(2)),trace)`, "(2, 123, 2, 123123)")
	// A field named get is not the eager intrinsic or method. Evaluate the
	// receiver once, the eager argument next, then force the captured cell twice.
	checkValue(t, trace+`struct Q{get:fn(lazy i64,i64)->i64}
		fn source(){mark(1);Q{get:fn(lazy x:i64,y:i64){x+x+y}}}
		(source().get(mark(2),mark(3)),trace)`, "(7, 1322)")
	checkValue(t, trace+`fn source(){mark(1);(fn(x:i64){x},0)}
		(source()[0](mark(2)),trace)`, "(2, 12)")
	checkValue(t, trace+`struct P{x:i64};method P.id<T>(self,x:T)->T{x}
		fn step(v:Option<P>)->Option<i64>{some(v?.id<i64>(mark(1)))}
		(step(none()),trace,false && step(some(P{x:0})).isSome(),trace,step(some(P{x:1})),trace)`, "(None, 0, false, 0, Some(1), 1)")
}

func TestCheckedCallSubmissionOrigin(t *testing.T) {
	run := checkedPair(t, Case{Name: t.Name()})
	defs := run(Step{File: "defs.mk", Source: `fn id<T>(x:T)->T{x};
macro inner(x){id<i64>(1/x)};
macro outer(x){inner(x)};`})
	if len(defs.Diagnostics) != 0 {
		t.Fatal(defs)
	}
	fault := run(Step{File: "call.mk", Source: `let keep=41;outer(0);let skipped=1`})
	want := []Diagnostic{{
		Kind: "runtime", Message: "division by zero",
		Location: Location{File: "defs.mk", Line: 2, Column: 25},
		Stack: []Frame{
			{Name: "inner", Location: Location{File: "defs.mk", Line: 3, Column: 16}},
			{Name: "outer", Location: Location{File: "call.mk", Line: 1, Column: 13}},
		},
	}}
	if !reflect.DeepEqual(fault.Diagnostics, want) {
		t.Fatalf("wrong source or expansion history: got %+v, want %+v", fault.Diagnostics, want)
	}
	if bad := run(Step{File: "bad.mk", Source: `let keep=0;id<i64>(skipped)`}); len(bad.Diagnostics) == 0 {
		t.Fatal("unexecuted declaration committed")
	}
	got := run(Step{File: "ok.mk", Source: `id(keep)+outer(1)`})
	if got.Value == nil || got.Value.Inspect != "42" {
		t.Fatal(got)
	}
}
