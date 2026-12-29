package conformance

import (
	"bytes"
	_ "embed"
	"strings"
	"testing"

	"monkey-go/src/engine"
	"monkey-go/src/repl"
	"monkey-go/src/verify"
)

//go:embed testdata/lazy_value.mk
var lazyModule string

// Inline the same definition for the REPL and phase-isolated benchmarks.
var lazyValue = strings.TrimPrefix(lazyModule, "export ")

func TestLazyValue(t *testing.T) {
	for _, tc := range []struct{ name, source, want string }{
		{"capture", `
			let mut calls=0
			let mut raw="bad"
			fn parse(){calls+=1;i64.parse(raw)}
			let unused=delay(fn(){calls+=100;ok(1/0)})
			let force=delay(parse)
			let alias=force
			let other=delay(parse)
			raw="42"
			let first=alias()
			raw="7";
			(first,force(),other(),calls)`, "(Ok(42), Ok(42), Ok(7), 2)"},
		{"error", `
			let mut calls=0
			let mut raw="bad"
			let force=delay(fn(){calls+=1;i64.parse(raw)})
			let first=force()
			raw="42";
			(first,force(),calls)`, "(Err(invalid_syntax), Err(invalid_syntax), 1)"},
		{"cycle", `
			let mut calls=0
			let mut a=fn()->Result<i64,String>{ok(0)}
			let b=delay(fn(){calls+=1;a()})
			a=delay(fn(){calls+=1;b()});
			(a(),b(),a(),calls)`, "(Err(lazy_busy), Err(lazy_busy), Err(lazy_busy), 2)"},
		{"reentry handled", `
			let mut force=fn()->Result<i64,String>{ok(0)}
			force=delay(fn()->Result<i64,String>{ok(force().unwrapOr(42))});
			(force(),force())`, "(Ok(42), Ok(42))"},
		{"by name and iterator", `
			let mut calls=0
			fn next(){calls+=1;calls}
			fn twice(lazy x:i64){(x,x)}
			let it=[0].iter().map(fn(_){next()})
			let force=delay(fn(){ok(next())});
			(calls,twice(next()),it.collect(),it.collect(),force(),force(),calls)`,
			"(0, (1, 2), [3], [4], Ok(5), Ok(5), 5)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkValue(t, lazyValue+tc.source, tc.want)
		})
	}
}

func TestLazyValueModule(t *testing.T) {
	const source = `
		let lib=import("lazy.mk")
		let json=import("std:json")
		struct Row { field: fn()->Result<json.Value,String> }
		let mut calls=0
		let row=Row{field:lib.delay(fn(){calls+=1;json.decode("[42]")})}
		let copy=row;
		(calls,copy.field(),row.field(),calls)`
	const want = "(0, Ok(Value.List([Value.Number(42)])), Ok(Value.List([Value.Number(42)])), 1)"
	runCheckedCase(t, Case{
		Name: t.Name(), Entry: "main.mk", Modules: map[string]string{"lazy.mk": lazyModule},
		Steps: []Step{{File: "main.mk", Source: source, Want: Outcome{Value: &Value{"TUPLE", want}}}},
	})
}

func TestLazyValueREPL(t *testing.T) {
	input := strings.TrimSpace(lazyValue) + `; ()
let mut calls=0; let force=delay(fn(){calls+=1;i64.parse("42")}); let alias=force; calls
(alias(),calls)
(force(),calls)
let fail=delay(fn(){calls+=1;i64.parse("bad")}); fail()
(fail(),calls)
let mut loop=fn()->Result<i64,String>{ok(0)}; loop=delay(fn(){calls+=1;loop()}); loop()
(loop(),calls)
let bad=delay(fn(){calls+=1;ok(1/0)}); calls
bad()
(bad(),calls)
exit
`
	var out, diag, vmOut, vmDiag bytes.Buffer
	if !repl.RunWithOptions(strings.NewReader(input), &out, &diag, engine.Options{Typed: true}) {
		t.Fatal("interpreter REPL I/O failure")
	}
	if !repl.RunWithVM(strings.NewReader(input), &vmOut, &vmDiag) {
		t.Fatal("VM REPL I/O failure")
	}
	const want = `>> 0
>> (Ok(42), 1)
>> (Ok(42), 1)
>> Err(invalid_syntax)
>> (Err(invalid_syntax), 2)
>> Err(lazy_busy)
>> (Err(lazy_busy), 3)
>> 3
>> >> (Err(lazy_busy), 4)
>> `
	const wantDiag = `<repl:9>:1:33: runtime error: division by zero
  | let bad=delay(fn(){calls+=1;ok(1/0)}); calls
  |                                 ^
  at compute (<repl:1>:9:22)
  at bad (<repl:10>:1:1)
`
	if out.String() != vmOut.String() || diag.String() != vmDiag.String() {
		t.Fatalf("interpreter: %q %q\nVM: %q %q", out.String(), diag.String(), vmOut.String(), vmDiag.String())
	}
	if !strings.HasSuffix(out.String(), want) {
		t.Errorf("REPL output %q, want suffix %q", out.String(), want)
	}
	if diag.String() != wantDiag {
		t.Errorf("REPL diagnostic %q, want %q", diag.String(), wantDiag)
	}
}

func TestLazyValueRequiresChecking(t *testing.T) {
	unchecked := engine.NewSession(engine.Options{}).Execute("unchecked.mk", lazyValue)
	if len(unchecked.Diagnostics) != 1 || !strings.Contains(unchecked.Diagnostics[0].Message, "require static checking") {
		t.Fatal(unchecked)
	}
}

func TestLazyValueRejectsConst(t *testing.T) {
	got := compareChecked(t, lazyValue+`print("skip"); const x=delay(fn(){ok(42)})`)
	if got.Stdout != "" {
		t.Errorf("unexpected output before const rejection: %q", got.Stdout)
	}
	if len(got.Diagnostics) != 1 || !strings.Contains(got.Diagnostics[0].Message, "const") {
		t.Fatalf("expected const diagnostic, got %v", got.Diagnostics)
	}
}

func TestLazyValueUnsupportedBySMT(t *testing.T) {
	checked := engine.AnalyzeTypes("lazy.mk", lazyValue+`fn f(n:i64){let force=delay(fn(){ok(n)});force().unwrapOr(0)}`)
	if len(checked.Diagnostics) != 0 {
		t.Fatal(checked.Diagnostics)
	}
	if _, err := verify.Build(checked, verify.Options{Function: "f"}); err == nil || !strings.Contains(err.Error(), "first-class closures") {
		t.Fatalf("expected unsupported closure, got %v", err)
	}
}
