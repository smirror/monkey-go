package verify_test

import (
	"bytes"
	"io"
	"monkey-go/src/diagnostic"
	"monkey-go/src/engine"
	"monkey-go/src/programio"
	"monkey-go/src/verify"
	"monkey-go/src/vm"
	"monkey-go/src/vmrepl"
	"os"
	"slices"
	"strings"
	"testing"
)

func effectExample(t *testing.T, heading string) string {
	t.Helper()
	page, err := os.ReadFile("../../docs/reference/verification-effects.md")
	if err != nil {
		t.Fatal(err)
	}
	_, section, ok := strings.Cut(string(page), "## "+heading+"\n")
	if !ok {
		t.Fatalf("missing section %s", heading)
	}
	_, block, opened := strings.Cut(section, "```monkey\n")
	src, _, closed := strings.Cut(block, "\n```")
	if !opened || !closed {
		t.Fatalf("missing example %s", heading)
	}
	return src
}

type effectRun struct{ name, src, stdin, stdout, want string }

func (tc effectRun) check(t *testing.T, backend string) {
	t.Helper()
	var out bytes.Buffer
	var lines *programio.Lines
	if tc.name != "denied" {
		lines = programio.NewLines(strings.NewReader(tc.stdin))
	}
	var got engine.Result
	if backend == "vm" {
		got = vmrepl.NewSession(vm.Options{Stdout: &out, Stdin: lines}).Execute("effects.mk", tc.src)
	} else {
		got = engine.NewSession(engine.Options{Typed: true, Stdout: &out, Stdin: lines}).Execute("effects.mk", tc.src)
	}
	if len(got.Diagnostics) != 0 || got.Value == nil {
		t.Fatalf("execution failed: %+v", got)
	}
	if got.Value.Inspect() != tc.want || out.String() != tc.stdout {
		t.Fatalf("got %s, output %q; want %s, %q", got.Value.Inspect(), out.String(), tc.want, tc.stdout)
	}
}

func TestEffectExamplesBothEngines(t *testing.T) {
	tickets := effectExample(t, "Ticket dispenser")
	seats := effectExample(t, "Confirm a reservation")
	for _, tc := range []effectRun{
		{"shared counter", tickets, "", "40\n41\n", "(41, 42, 42)"},
		{"confirmed", seats, "\n", "1\n", "(true, 1)"},
		{"declined", seats, "no\n", "3\n", "(false, 3)"},
		{"EOF", seats, "", "3\n", "(false, 3)"},
		{"denied", seats, "", "3\n", "(false, 3)"},
		{"insufficient", strings.Replace(seats, "reserve(2)", "reserve(4)", 1), "\n", "3\n", "(false, 3)"},
	} {
		for _, backend := range []string{"interpreter", "vm"} {
			t.Run(tc.name+"/"+backend, func(t *testing.T) { tc.check(t, backend) })
		}
	}
}

// The output assumption matters: neither engine promises a normal return
// when the host rejects the write, even for a counter satisfying room.
type failedEffectWriter struct{}

func (failedEffectWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestEffectPrintAssumption(t *testing.T) {
	src := effectExample(t, "Ticket dispenser")
	for _, run := range []func(string, string) engine.Result{
		engine.NewSession(engine.Options{Typed: true, Stdout: failedEffectWriter{}}).Execute,
		vmrepl.NewSession(vm.Options{Stdout: failedEffectWriter{}}).Execute,
	} {
		got := run("tickets.mk", src)
		if len(got.Diagnostics) == 0 || got.Diagnostics[0].Kind != diagnostic.IO {
			t.Fatalf("expected writer failure, got %+v", got)
		}
	}
}

func effectQuery(t *testing.T, src string, opts verify.Options, model verify.EffectContract) verify.Query {
	t.Helper()
	checked := engine.AnalyzeTypes("effects.mk", src)
	if len(checked.Diagnostics) != 0 {
		t.Fatal(checked.Diagnostics)
	}
	q, err := verify.BuildWithEffects(checked, opts, model)
	if err != nil {
		t.Fatal(err)
	}
	// Reusing the same checked program must not grant ordinary Build effects.
	if _, err := verify.Build(checked, verify.Options{Function: opts.Function, MaxLoopIterations: opts.MaxLoopIterations}); err == nil {
		t.Fatal("ordinary verification accepted effects")
	}
	return q
}

// Build and inspect every query before the optional solver subtest. A
// missing executable must skip only solving, not the next example.
func checkEffectQuery(t *testing.T, q verify.Query, want verify.Status) {
	t.Helper()
	if !strings.Contains(q.SMTLIB, "(assert (or (not ") {
		t.Fatal("missing counterexample assertion")
	}
	t.Run("Z3", func(t *testing.T) { checkQuery(t, q, want) })
}

func TestEffectExamples(t *testing.T) {
	tickets := effectExample(t, "Ticket dispenser")
	seats := effectExample(t, "Confirm a reservation")
	issue := verify.Options{Function: "issue", Requires: "room", Ensures: "issued", MaxLoopIterations: 1}
	counter := verify.EffectContract{Capture: "nextTicket", AssumePrintSuccess: true}
	reserve := verify.Options{Function: "reserve", Ensures: "reserved", MaxLoopIterations: 1}
	booking := verify.EffectContract{Capture: "seats", Input: true, AssumePrintSuccess: true}
	q := effectQuery(t, seats, reserve, booking)
	if !slices.Equal(q.Inputs, []verify.Input{{Name: "count", Symbol: "p0"}, {Name: "before:seats", Symbol: "p1"}, {Name: "input()", Symbol: "p2"}}) {
		t.Fatalf("unexpected witnesses: %+v", q.Inputs)
	}
	t.Run("reservation", func(t *testing.T) { checkEffectQuery(t, q, verify.Verified) })
	t.Run("tickets", func(t *testing.T) {
		checkEffectQuery(t, effectQuery(t, tickets, issue, counter), verify.Verified)
	})
	t.Run("tickets without room", func(t *testing.T) {
		unguarded := issue
		unguarded.Requires = ""
		checkEffectQuery(t, effectQuery(t, tickets, unguarded, counter), verify.Failed)
	})
	for _, change := range []struct{ name, from, to string }{
		{"state", "seats -= count", "seats = 0"},
		{"output", "print(seats)", "print(count)"},
		{"EOF", "_ => false", "Ok(None) => true, _ => false"},
		{"error", "_ => false", "Err(_) => true, _ => false"},
		{"capacity", "count <= seats", "true"},
	} {
		t.Run(change.name, func(t *testing.T) {
			changed := strings.Replace(seats, change.from, change.to, 1)
			if changed == seats {
				t.Fatal("example mutation did not match")
			}
			checkEffectQuery(t, effectQuery(t, changed, reserve, booking), verify.Failed)
		})
	}
}

func TestEffectObligations(t *testing.T) {
	capture := verify.EffectContract{Capture: "n"}
	output := verify.EffectContract{AssumePrintSuccess: true}
	input := verify.EffectContract{Input: true}
	const toggle = `let mut n=false;fn f(){n = !n; n};fn post(old:Bool,now:Bool,r:Bool){now != old && r == now}`
	const read = `fn f(){let line=input();line.isOk()};fn post(line:Result<Option<String>,String>,r:Bool){r}`
	for _, tc := range []struct {
		name, src, requires string
		model               verify.EffectContract
		prove               bool
		want                verify.Status
	}{
		{"capture only", toggle, "", capture, false, verify.Verified},
		{"prove still applies", toggle, "", capture, true, verify.Failed},
		{"wrong exit state", `let mut n=0;fn f(){n=1;0};fn post(old:i64,now:i64,r:i64){now==0}`, "", capture, false, verify.Failed},
		{"unsafe discarded update", `let mut n=0;fn f(){n+=1;n=0;0};fn post(old:i64,now:i64,r:i64){now==0}`, "", capture, false, verify.Failed},
		{"unsafe pre", `let mut n=0;fn f(){n};fn pre(old:i64){1/old==0};fn post(old:i64,now:i64,r:i64){true}`, "pre", capture, false, verify.Failed},
		{"unsafe post", `let mut n=0;fn f(){n};fn post(old:i64,now:i64,r:i64){1/now==0}`, "", capture, false, verify.Failed},
		{"cutoff", `let mut n=0;fn f(){while n>0 {n-=1};n};fn post(old:i64,now:i64,r:i64){true}`, "", capture, false, verify.Failed},
		{"final return after print and update", `let mut n=false;fn f(){print(n);n = !n;return n};fn post(old:Bool,now:Bool,line:Bool,r:Bool){line==old && now!=old && r==now}`, "", verify.EffectContract{Capture: "n", AssumePrintSuccess: true}, false, verify.Verified},
		{"print result", `fn f(s:String){print(s)};fn post(s:String,line:String,r:Unit){s==line}`, "", output, false, verify.Verified},
		{"unsafe before print", `fn f(x:i64){1/x;print(true);return 0};fn post(x:i64,line:Bool,r:i64){true}`, "", output, false, verify.Failed},
		{"unsafe print argument", `fn f(x:i64){print(1/x);0};fn post(x:i64,line:i64,r:i64){true}`, "", output, false, verify.Failed},
		{"arbitrary input", read, "", input, false, verify.Failed},
		{"conditional input", read + `;fn readable(line:Result<Option<String>,String>){line.isOk()}`, "readable", input, false, verify.Verified},
	} {
		t.Run(tc.name, func(t *testing.T) {
			opts := verify.Options{Function: "f", Requires: tc.requires, Ensures: "post", Prove: tc.prove, MaxLoopIterations: 1}
			checkEffectQuery(t, effectQuery(t, tc.src, opts, tc.model), tc.want)
		})
	}
}

func TestEffectRejections(t *testing.T) {
	capture := verify.EffectContract{Capture: "n"}
	output := verify.EffectContract{AssumePrintSuccess: true}
	input := verify.EffectContract{Input: true}
	const statePost = `;fn post(old:i64,now:i64,r:i64){true}`
	const outPost = `;fn post(out:i64,r:i64){true}`
	const inPost = `;fn post(incoming:Result<Option<String>,String>,r:i64){true}`
	for _, tc := range []struct {
		name, src string
		model     verify.EffectContract
	}{
		{"no effects", `fn f(){0};fn post(r:i64){true}`, verify.EffectContract{}},
		{"missing capture", `fn f(){0}` + statePost, capture},
		{"generic", `let mut n=1;fn f<T>(x:T){n}` + statePost, capture},
		{"lazy parameter", `let mut n=1;fn f(lazy x:i64){n+x};fn post(x:i64,old:i64,now:i64,r:i64){true}`, capture},
		{"immutable", `let n=1;fn f(){n}` + statePost, capture},
		{"not captured", `let mut n=1;fn f(){let n=0;n}` + statePost, capture},
		{"later shadow", `let mut n=1;fn f(){n};let mut n=2` + statePost, capture},
		{"aggregate cell", `let mut n=[1];fn f(){n[0]};fn post(old:Array<i64>,now:Array<i64>,r:i64){true}`, capture},
		{"second cell", `let mut n=1;let mut m=1;fn f(){m+=1;n}` + statePost, capture},
		{"callee capture", `let mut n=1;fn g(){n+=1};fn f(){g();n}` + statePost, capture},
		{"predicate capture", `let mut n=1;fn f(){n};fn post(old:i64,now:i64,r:i64){r==n}`, capture},
		{"predicate IO", `let mut n=1;fn f(){n};fn post(old:i64,now:i64,r:i64){print(now);true}`, capture},
		{"undeclared print", `let mut n=1;fn f(){print(n);n}` + statePost, capture},
		{"undeclared input", `let mut n=1;fn f(){let x=input();n}` + statePost, capture},
		{"early return", `let mut n=1;fn f(){if n==1{return n};n}` + statePost, capture},
		{"inline clause", `let mut n=1;fn f()->i64 requires{true}{n}` + statePost, capture},
		{"missing observation", `let mut n=1;fn f(){n};fn post(old:i64,r:i64){true}`, capture},
		{"wrong observation type", `let mut n=1;fn f(){n};fn post(old:i64,now:Bool,r:i64){true}`, capture},
		{"propagation in final return", `fn f(x:Option<i64>)->Option<i64>{print(1);return some(x?)};fn post(x:Option<i64>,out:i64,r:Option<i64>){true}`, output},
		{"nested return skips print", `fn f(x:Bool)->i64{let y=if x{return 0}else{1};print(y);return y};fn post(x:Bool,out:i64,r:i64){true}`, output},
		{"deferred print", `fn f(){defer print(1);0}` + outPost, output},
		{"extra print", `fn f(){print(1);print(2);0}` + outPost, output},
		{"nested print", `fn f(){if false {print(1)};print(2);0}` + outPost, output},
		{"unsupported print argument", `fn f(){print(input());0}` + outPost, output},
		{"aggregate print", `fn f(){print([1]);0};fn post(out:Array<i64>,r:i64){true}`, output},
		{"conversion is not print", `fn f(){i64(1);0}` + outPost, output},
		{"multiple arguments", `fn f(){print(1,2);0}` + outPost, output},
		{"no print", `fn f(){0}` + outPost, output},
		{"shadow print", `fn print(x:i64){x};fn f(){print(1);0}` + outPost, output},
		{"hidden IO", `fn g(){print(2)};fn f(){print(1);g();0}` + outPost, output},
		{"other IO", `fn f(){print(1);read_file("x");0}` + outPost, output},
		{"mutable input", `fn f(){let mut a=input();0}` + inPost, input},
		{"widened input", `fn f(){let a:Result<Option<String>,String>|Bool=input();0}` + inPost, input},
		{"input prompt", `fn f(){let a=input("?");0}` + inPost, input},
		{"shadow input", `fn input()->Result<Option<String>,String>{err("denied")};fn f(){let a=input();0}` + inPost, input},
		{"extra input", `fn f(){let a=input();input();0}` + inPost, input},
		{"late input", `fn f(){1;let a=input();0}` + inPost, input},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checked := engine.AnalyzeTypes("effects.mk", tc.src)
			if len(checked.Diagnostics) != 0 {
				t.Fatal(checked.Diagnostics)
			}
			opts := verify.Options{Function: "f", Ensures: "post", MaxLoopIterations: 1}
			if q, err := verify.BuildWithEffects(checked, opts, tc.model); err == nil || q.SMTLIB != "" {
				t.Fatalf("expected rejection, got %v, %s", err, q.Script())
			}
		})
	}
}

func TestEffectOptions(t *testing.T) {
	checked := engine.AnalyzeTypes("tickets.mk", effectExample(t, "Ticket dispenser"))
	model := verify.EffectContract{Capture: "nextTicket", AssumePrintSuccess: true}
	for _, opts := range []verify.Options{
		{Function: "issue", Ensures: "issued", MaxLoopIterations: 33},
		{Function: "missing", Ensures: "issued", MaxLoopIterations: 1},
		{Function: "issue", Requires: "issued", Ensures: "issued", MaxLoopIterations: 1},
		{Function: "issue", MaxLoopIterations: 1},
		{Function: "issue", Ensures: "issued"},
		{Function: "issue", Ensures: "issued", MaxLoopIterations: 1, MaxRecursionDepth: 1},
	} {
		if _, err := verify.BuildWithEffects(checked, opts, model); err == nil {
			t.Fatalf("unexpectedly accepted %+v", opts)
		}
	}
}
