package verify_test

import (
	"fmt"
	"monkey-go/src/engine"
	"monkey-go/src/verify"
	"monkey-go/src/vm"
	"monkey-go/src/vmrepl"
	"strings"
	"testing"
)

func TestSymbolicCase(t *testing.T) {
	for _, raw := range []string{
		"", "a", "Z", "\xff", "aZéßẞİıſK", "ĹĺǅςΣσ", "აⱥȺ𐐀𐐨💠é",
		"\xffa\xc0\x80\xed\xa0\x80É\xf0\x90\x80", "\u007f\u0080\u07ff\u0800\uffff\U00010000\U0010ffff",
	} {
		t.Run(fmt.Sprintf("%q", raw), func(t *testing.T) {
			source := fmt.Sprintf(`fn f(s:String){s!="%s" || (s.upper()=="%s" && s.lower()=="%s")}`, raw, strings.ToUpper(raw), strings.ToLower(raw))
			program := source + `; f("` + raw + `")`
			checkCaseRuntime(t, program)
			q := build(t, source, verify.Options{Function: "f", Prove: true})
			checkQuery(t, q, verify.Verified)
		})
	}
}

func checkCaseRuntime(t *testing.T, program string) {
	t.Helper()
	interp := engine.NewSession(engine.Options{Typed: true}).Execute("case.mk", program)
	compiled := vmrepl.NewSession(vm.Options{}).Execute("case.mk", program)
	for _, result := range []engine.Result{interp, compiled} {
		if len(result.Diagnostics) != 0 {
			t.Fatal(result.Diagnostics)
		}
		if result.Value == nil || result.Value.Inspect() != "true" {
			t.Fatalf("%q: got %v", program, result.Value)
		}
	}
}

func TestSymbolicCaseLength(t *testing.T) {
	source := `fn f(s:String){s.upper().len()==s.len() && s.upper().lower().len()==s.len()}`
	checkQuery(t, build(t, source, verify.Options{Function: "f", Prove: true}), verify.Verified)
}

func TestSymbolicCaseCounterexamples(t *testing.T) {
	for _, source := range []string{
		`fn f(s:String){s!="ß" || s.upper()=="SS"}`,
		`fn f(s:String){s!="K" || s.lower()==s}`,
		`fn f(s:String){s!="ı" || s.upper().lower()==s}`,
		`fn f(s:String){s!="` + "\xff" + `" || s.lower()==s}`,
		`fn f(s:String){s!="a" || s.upper().get(0)==s.get(0)}`,
		`fn f(s:String){s.upper()==s}`,
		`fn f(s:String){s.lower()==s}`,
		`fn bad(s:String){let n=1/0;s};fn f(s:String){bad(s).upper().len()==s.len()}`,
	} {
		t.Run(source, func(t *testing.T) {
			checkQuery(t, build(t, source, verify.Options{Function: "f", Prove: true}), verify.Failed)
		})
	}
}

func TestSymbolicCaseTableSharing(t *testing.T) {
	// Enough room for one table but not one per call.
	source := `fn f(s:String){let a="` + strings.Repeat("a", 3600) + `"; s` + strings.Repeat(".upper().lower()", 8) + `}`
	q := build(t, source, verify.Options{Function: "f"})
	if strings.Count(q.SMTLIB, "(define-fun caseDelta ") != 1 {
		t.Fatal("expected one Unicode case table per query")
	}
}
