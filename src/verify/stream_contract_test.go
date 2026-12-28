package verify_test

import (
	"context"
	"monkey-go/src/engine"
	"monkey-go/src/verify"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"
)

var streamOpts = verify.Options{Function: "f", Prove: true}

func streamQuery(t *testing.T, src string, c verify.StreamContract) verify.Query {
	t.Helper()
	checked := engine.AnalyzeTypes("stream.mk", src)
	if len(checked.Diagnostics) != 0 {
		t.Fatalf("%s: %v", src, checked.Diagnostics)
	}
	if _, err := verify.Build(checked, streamOpts); err == nil {
		t.Fatal("ordinary verification accepted a stream")
	}
	q, err := verify.BuildWithStream(checked, streamOpts, c)
	if err != nil {
		t.Fatalf("%s: %v", src, err)
	}
	if !strings.Contains(q.SMTLIB, "(assert ") || !strings.Contains(q.SMTLIB, "(define-fun ") {
		t.Fatal("missing counterexample query or guarded state")
	}
	return q
}

// Build and inspect every query even in the solver-free test job.
func streamSolve(t *testing.T, q verify.Query, want verify.Status) {
	t.Helper()
	if _, err := exec.LookPath("z3"); err != nil {
		if os.Getenv("MONKEY_REQUIRE_Z3") == "1" {
			t.Fatal(err)
		}
		return
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	r, err := verify.Solve(ctx, q)
	if err != nil || r.Status != want {
		t.Fatalf("got %+v %v, want %s\n%s", r, err, want, q.Script())
	}
}

func TestStreamContractOperations(t *testing.T) {
	input := verify.StreamContract{Lines: []string{"a", "bb"}, End: "eof"}
	for _, tc := range []struct{ name, setup, claim string }{
		{"next", "", `inputStream().next()==ok(some("a"))`},
		{"map", "", `inputStream().map(fn(s){s.len()}).collect()==ok([1,2])`},
		{"filter", "", `inputStream().filter(fn(s){s.len()>1}).collect()==ok(["bb"])`},
		{"take", "", `inputStream().take(1).collect()==ok(["a"])`},
		{"collect", "", `inputStream().collect()==ok(["a","bb"])`},
		{"close", `let s=inputStream();`, `s.close().isOk() && !s.next().isOk()`},
		{"use", "", `inputStream().use(fn(s){s.next()})==ok(some("a"))`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			conflict := verify.StreamContract{End: "eof", CloseError: tc.name == "close"}
			for _, inverse := range []bool{false, true} {
				claim := tc.claim
				match, miss := verify.Verified, verify.Failed
				if inverse {
					claim = "!(" + claim + ")"
					match, miss = miss, match
				}
				src := "fn f() -> Bool {" + tc.setup + claim + "}"
				streamParity(t, src, input, strconv.FormatBool(!inverse))
				streamParity(t, src, conflict, strconv.FormatBool(inverse))
				streamSolve(t, streamQuery(t, src, input), match)
				streamSolve(t, streamQuery(t, src, conflict), miss)
				unknown := verify.Failed
				if tc.name == "close" {
					unknown = match
				}
				streamSolve(t, streamQuery(t, src, verify.StreamContract{End: "unknown"}), unknown)
			}
		})
	}
}

func TestStreamSymbolicSafety(t *testing.T) {
	for _, tc := range []struct {
		name, param, body, end string
		want                   verify.Status
	}{
		{"captured", "n:i64", `inputStream().map(fn(s){n-n+s.len()}).collect()==ok([1,2])`, "eof", verify.Verified},
		{"overflow", "n:i64", `inputStream().map(fn(s){n+s.len()}).collect().isOk()`, "eof", verify.Failed},
		{"subtraction overflow before division", "n:i64", `inputStream().filter(fn(s){s.len()!=n}).map(fn(s){let x=s.len()-n; x/x}).collect().isOk()`, "eof", verify.Failed},
		{"safe division", "n:i64", `inputStream().filter(fn(s){n!=0}).map(fn(s){n/n}).collect().isOk()`, "eof", verify.Verified},
		{"predicate", "n:i64", `let s=inputStream().filter(fn(x){x.len()>n}).take(1);let r=s.next();(n<1 && r==ok(some("a"))) || (n==1 && r==ok(some("bb"))) || (n>=2 && r==ok(none()))`, "eof", verify.Verified},
		{"symbolic demand", "n:i64", `let s=inputStream().take(n);s.collect().isOk()`, "eof", verify.Failed},
		{"short circuit state", "b:Bool", `let s=inputStream();let r=b && s.next().isOk();let x=s.next();(r && x==ok(some("bb"))) || (!r && x==ok(some("a")))`, "unknown", verify.Verified},
		{"reachable cutoff", "b:Bool", `b || inputStream().collect().isOk()`, "unknown", verify.Failed},
		{"early release", "b:Bool", `let s=inputStream().filter(fn(x){b || x.len()==2}).take(1);s.collect().isOk() && s.next()==ok(none())`, "unknown", verify.Verified},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := streamQuery(t, "fn f("+tc.param+")->Bool{"+tc.body+"}", verify.StreamContract{Lines: []string{"a", "bb"}, End: tc.end})
			if len(q.Inputs) != 1 || strings.Count(q.SMTLIB, q.Inputs[0].Symbol) < 2 {
				t.Fatal("missing symbolic parameter")
			}
			streamSolve(t, q, tc.want)
		})
	}
}

func TestStreamContractBoundary(t *testing.T) {
	valid := engine.AnalyzeTypes("stream.mk", `fn f(){inputStream().next().isOk()}`)
	for _, c := range []verify.StreamContract{
		{}, {End: "maybe"}, {End: "eof", Lines: []string{"\xff"}}, {End: "eof", Lines: []string{"a\nb"}}, {End: "eof", Lines: make([]string, 33)},
		{End: "eof", Lines: []string{strings.Repeat("a", 4096)}}, {End: "eof", Lines: []string{strings.Repeat("b", 4097)}}, {End: "eof", Unavailable: true, CloseError: true},
	} {
		if _, err := verify.BuildWithStream(valid, streamOpts, c); err == nil {
			t.Fatal("accepted invalid or over-budget stream contract")
		}
	}
	input := verify.StreamContract{End: "eof", Lines: []string{"a"}}
	if _, err := verify.BuildWithStream(nil, streamOpts, input); err == nil {
		t.Fatal("missing analysis")
	}
	for _, opts := range []verify.Options{{Function: "missing"}, {Function: "f", Requires: "missing"}, {Function: "f", Ensures: "missing"}} {
		if _, err := verify.BuildWithStream(valid, opts, input); err == nil {
			t.Fatal("missing function or contract")
		}
	}
}

func TestStreamRejectedPrograms(t *testing.T) {
	input := verify.StreamContract{End: "eof", Lines: []string{"a"}}
	for _, src := range []string{
		`fn f(s:Stream<String>){s.next().isOk()}`,
		`fn f(){inputStream()}`,
		`fn f(){inputStream().use(fn(x){ok(x)}).isOk()}`,
		`fn f(){let mut s=inputStream();s.next().isOk()}`,
		`fn f(){let s=inputStream();while(false){s.next()};true}`,
		`fn f(){inputStream().use(fn(a)->Result<i64,String>{let x=a.next()?;ok(1)}).isOk()}`,
		`fn f(){let r=input();inputStream().next().isOk()}`,
		`fn f(){true && input().isOk()}`,
		`fn f(){inputStream().next().isOk()==input().isOk()}`,
		`fn f(){inputStream().next().unwrapOr(input().unwrapOr(none())).isSome()}`,
		`fn f(){let s=inputStream();s==s}`,
		`fn f(){let s=inputStream();if(true){s.next().isOk()}else{false}}`,
		`fn f(){inputStream().use(fn(x){print(x);x.next()}).isOk()}`,
		`fn f(){inputStream().map(fn(x){print(x);x}).collect().isOk()}`,
		`fn f(){inputStream().map(fn(x){inputStream()}).collect().isOk()}`,
		`fn count(x:String){x.len()};fn f(){inputStream().map(count).collect().isOk()}`,
		`fn inputStream(){input_stream()};fn f(){inputStream().next().isOk()}`,
		`fn f(){!inputStream().take(input().unwrapOr(none()).unwrapOr("").len()).next().isOk()}`,
	} {
		t.Run(src, func(t *testing.T) {
			checked := engine.AnalyzeTypes("stream.mk", src)
			if len(checked.Diagnostics) != 0 {
				t.Fatal(checked.Diagnostics)
			}
			if _, err := verify.BuildWithStream(checked, streamOpts, input); err == nil {
				t.Fatal("accepted unsupported stream program")
			}
		})
	}
}

func TestStreamEagerCallbackArgument(t *testing.T) {
	const factory = `fn makeCallback(){let n=1/0;fn(x:Stream<String>){x.next()}};`
	for _, tc := range []struct {
		body   string
		denied bool
	}{
		{`inputStream().use(makeCallback()).isOk()`, true},
		{`inputStream().use(fn(a){a.use(makeCallback())}).isOk()`, false},
		{`let s=inputStream();s.map(fn(x){s.use(makeCallback()).isOk()}).collect().isOk()`, false},
	} {
		c := verify.StreamContract{End: "eof", Unavailable: tc.denied}
		if !tc.denied {
			c.Lines = []string{"a"}
		}
		src := factory + "fn f()->Bool{" + tc.body + "}"
		checked := engine.AnalyzeTypes("stream.mk", src)
		if len(checked.Diagnostics) != 0 {
			t.Fatal(checked.Diagnostics)
		}
		if _, err := verify.BuildWithStream(checked, streamOpts, c); err == nil {
			t.Fatal("discarded eager callback argument")
		}
		streamParity(t, src, c, "division by zero")
	}
}

func TestStreamInlineConditions(t *testing.T) {
	for _, tc := range []struct {
		condition string
		want      verify.Status
	}{
		{"requires{n>=0 && n<=1} ensures(r){r}", verify.Verified},
		{"requires{n>=0 && n<=1} ensures(r){!r}", verify.Failed},
		{"requires{n>=0}", verify.Failed},
	} {
		src := "fn f(n:i64)->Bool " + tc.condition + " {inputStream().take(n).collect().isOk()}"
		q := streamQuery(t, src, verify.StreamContract{Lines: []string{"a"}, End: "unknown"})
		streamSolve(t, q, tc.want)
	}
}

func TestStreamTailObligations(t *testing.T) {
	for _, tc := range []struct {
		end, body string
		want      verify.Status
	}{
		{"unknown", `let long = inputStream().map(fn(s){s.len()}).filter(fn(n){n > 1}); long.take(1).collect() == ok([2])`, verify.Failed},
		{"unknown", `let s=inputStream();s.next().isOk() && s.next().isOk()`, verify.Failed},
		{"unknown", `let s=inputStream();s.next().isOk() && !s.next().isOk()`, verify.Failed},
		{"unknown", `inputStream().take(1).filter(fn(s){false}).collect().isOk()`, verify.Verified},
		{"unknown", `inputStream().filter(fn(s){false}).take(1).collect().isOk()`, verify.Failed},
		{"unknown", `inputStream().use(fn(s){s.next()})==ok(some("a"))`, verify.Verified},
		{"invalid_utf8", `inputStream().collect()==err("invalid_utf8") && inputStream().next().isOk()`, verify.Failed},
		{"cancelled", `inputStream().collect()==err("cancelled")`, verify.Verified},
	} {
		t.Run(tc.body, func(t *testing.T) {
			q := streamQuery(t, "fn f()->Bool{"+tc.body+"}", verify.StreamContract{Lines: []string{"a"}, End: tc.end})
			streamSolve(t, q, tc.want)
		})
	}
}

func TestStreamAfterReadError(t *testing.T) {
	for _, code := range []string{"invalid_utf8", "io_error", "cancelled"} {
		t.Run(code, func(t *testing.T) {
			c := verify.StreamContract{Lines: []string{"a"}, End: code}
			first := `let s=inputStream();let r=s.collect();r==err("` + code + `") && s.next()==err("stream_consumed")`
			zero := ` && inputStream().take(0).collect().isOk()`
			retry := `inputStream().next()==err("` + code + `")`
			for _, prefix := range []string{first, first + zero} {
				streamSolve(t, streamQuery(t, "fn f()->Bool{"+prefix+"}", c), verify.Verified)
				for _, claim := range []string{retry, "!(" + retry + ")"} {
					src := "fn f()->Bool{" + prefix + " && " + claim + "}"
					streamSolve(t, streamQuery(t, src, c), verify.Failed)
				}
			}
		})
	}
}
