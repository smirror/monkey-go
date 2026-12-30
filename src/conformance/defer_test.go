package conformance

import (
	"bytes"
	"monkey-go/src/engine"
	"strings"
	"testing"
)

func assertDeferOutcome(t *testing.T, got Outcome, result, trace string) {
	t.Helper()
	if len(got.Diagnostics) != 0 || got.Value == nil {
		t.Fatalf("got %+v, want %s with output %q", got, result, trace)
	}
	if got.Value.Inspect != result || got.Stdout != trace {
		t.Fatalf("got %s with output %q, want %s with output %q", got.Value.Inspect, got.Stdout, result, trace)
	}
}

// The checked pair also compares the full diagnostic spans and stack frames.
func TestDeferAcrossEngines(t *testing.T) {
	for _, tc := range []struct{ name, source, trace, result string }{
		{"registration versus capture", `fn demo(){
			let mut x=1; defer print(x); defer { print(x); print("done") }
			x=2; ()
		}; demo(); 42`, "2\ndone\n1\n", "42"},
		{"block result", `fn demo(){let mut n=0;
			let x=if true {defer {n=7; ()}; n} else {9};
			defer {n=8; ()}; (x,n)
		}; demo()`, "", "(0, 7)"},
		{"nested return", `fn f(x){defer print(1); if x {defer print(2); return 42}; defer print(3); 0}; f(true)`, "2\n1\n", "42"},
		{"per iteration", `fn visit(){for i in range(3){defer print(i); if i==0{continue} if i==1{break}}; print("after")}; visit(); 42`, "0\n1\nafter\n", "42"},
		{"labeled exits", `fn visit(){defer print(9); outer: for i in range(4){
			defer print(i); for j in range(2){defer print(7); if i==0 {continue outer}; break outer}
		};print(8)}; visit();42`, "7\n0\n7\n1\n8\n9\n", "42"},
		{"preserve callee", `fn f(){let mut g=fn(){print(1)};defer g();g=fn(){print(2)};defer g();42};f()`, "2\n1\n", "42"},
		{"nested cleanup", `fn f(){defer print(1);defer {defer print(2); print(3)};42};f()`, "3\n2\n1\n", "42"},
		{"lazy", `fn twice(lazy x){print(x);print(x)};fn f(){let mut n=1;defer twice(n=n+1);print(n);42};f()`, "1\n2\n3\n", "42"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := compareChecked(t, tc.source)
			var buf bytes.Buffer
			s := engine.NewSession(engine.Options{Stdout: &buf})
			u := snapshot(s.Execute("unchecked.mk", tc.source), buf.String())
			assertDeferOutcome(t, got, tc.result, tc.trace)
			assertDeferOutcome(t, u, tc.result, tc.trace)
		})
	}
}

func TestDeferCheckedCalls(t *testing.T) {
	for _, tc := range []struct{ name, source, trace, result string }{
		{"method", `struct P{x:i64}; method P.show<T>(self,x:T){print(self.x);print(x)}
		fn p(){print(1);P{x:4}}; fn arg(){print(2);5};fn f(){defer p().show<i64>(arg());print(3);42};f()`, "1\n2\n3\n4\n5\n", "42"},
		{"propagate in argument", `fn f(x:Option<i64>)->Option<i64>{defer print(1);defer print(x?);some(42)};(f(none()),f(some(2)))`, "1\n2\n1\n", "(None, Some(42))"},
		{"propagate after registration", `fn f(x:Result<i64,String>)->Result<i64,String>{defer print(1);let n=x?;ok(n)};f(err("stop"))`, "1\n", "Err(stop)"},
		{"recursion", `fn f(x:i64)->i64{defer print(x);if x==0 {0} else {f(x-1)+1}};f(2)`, "0\n1\n2\n", "2"},
		{"match arm", `fn f(x:Option<i64>){let y=match x{Some(n)=>{defer print(n);42},None=>0};print(9);y};f(some(7))`, "7\n9\n", "42"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := compareChecked(t, tc.source)
			assertDeferOutcome(t, got, tc.result, tc.trace)
		})
	}
}

func TestDeferErrorsAndRecovery(t *testing.T) {
	run := checkedPair(t, Case{Name: t.Name()})
	defs := run(Step{File: "defs.mk", Source: `fn fail(x:i64){print(2/x)}
fn f(x:i64){
    defer print(1);
    defer fail(0);
    defer print(2);
    42/x
}`})
	if len(defs.Diagnostics) != 0 {
		t.Fatal(defs)
	}
	assertDeferErrors(t, run(Step{File: "call.mk", Source: `f(0)`}), 6, 1)
	assertDeferErrors(t, run(Step{File: "call.mk", Source: `f(1)`}), 1)
	assertDeferOutcome(t, run(Step{File: "next.mk", Source: `42`}), "42", "")
}

func assertDeferErrors(t *testing.T, got Outcome, lines ...int) {
	t.Helper()
	if got.Stdout != "2\n1\n" || len(got.Diagnostics) != len(lines) {
		t.Fatalf("got %+v, want errors on lines %v", got, lines)
	}
	for i, line := range lines {
		assertDeferDiagnostic(t, got.Diagnostics[i], i, line)
	}
}

func assertDeferDiagnostic(t *testing.T, d Diagnostic, i, line int) {
	t.Helper()
	if d.Kind != "runtime" || !strings.Contains(d.Message, "division by zero") {
		t.Fatalf("report %d: %+v", i, d)
	}
	if d.File != "defs.mk" || d.Line != line {
		t.Fatalf("report %d: %+v, want defs.mk:%d", i, d, line)
	}
}
