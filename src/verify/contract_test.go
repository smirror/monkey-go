package verify_test

import (
	"context"
	"monkey-go/src/engine"
	"monkey-go/src/formatter"
	"monkey-go/src/verify"
	"strings"
	"testing"
)

const increment = "fn inc(x:i64)->i64 requires{x < 9223372036854775807} ensures(r){r-1==x}{x+1}"

func TestInlineContractMatchesExternal(t *testing.T) {
	const fits = "x < 9223372036854775807"
	const exact = "r - 1 == x"
	for _, tc := range []struct {
		name, pre, post string
		want            verify.Status
	}{
		{"increment", fits, exact, verify.Verified},
		{"unbounded", "", exact, verify.Failed},
		{"invalidResult", fits, "r == x", verify.Failed},
		{"unsafePre", "1 / x == 1", exact, verify.Failed},
		{"unsafePost", fits, "1 / (r - r) == 1", verify.Failed},
		{"emptyDomain", "false", "false", verify.Verified},
		{"trivialPost", fits, "true", verify.Verified},
	} {
		t.Run(tc.name, func(t *testing.T) {
			opts := verify.Options{Function: "inc", Ensures: "exact"}
			external := "fn inc(x:i64)->i64{x+1}\nfn exact(x:i64,r:i64)->Bool{" + tc.post + "}"
			inline := "fn inc(x:i64)->i64 "
			if tc.pre != "" {
				opts.Requires = "fits"
				external += "\nfn fits(x:i64)->Bool{" + tc.pre + "}"
				inline += "requires{" + tc.pre + "}"
			}
			inline += "ensures(r){" + tc.post + "}{x+1}"
			got := build(t, inline, verify.Options{Function: "inc"})
			if want := build(t, external, opts); got.Script() != want.Script() {
				t.Fatal(got.Script(), want.Script())
			}
			checkContractLayout(t, inline, got)
			checkQuery(t, got, tc.want)
		})
	}
}

func checkContractLayout(t *testing.T, source string, want verify.Query) {
	t.Helper()
	layout, d := formatter.Format("contract.mk", source)
	if len(d) > 0 {
		t.Fatal(d)
	}
	again, d := formatter.Format("contract.mk", layout)
	if len(d) > 0 || again != layout {
		t.Fatalf("unstable layout %q -> %q: %v", layout, again, d)
	}
	if got := build(t, layout, verify.Options{Function: "inc"}); got.Script() != want.Script() {
		t.Fatalf("query changed after formatting %s", layout)
	}
}

func TestInlineContractSelection(t *testing.T) {
	for _, tc := range []struct {
		src     string
		options verify.Options
		want    verify.Status
	}{
		{increment + ";fn f(x:i64)->i64{inc(x)}", verify.Options{Function: "f"}, verify.Failed},
		{"fn f(x:i64)->Bool ensures(r){true}{false}", verify.Options{Function: "f", Prove: true}, verify.Failed},
		{"fn f(x:i64)->Bool ensures(r){false}{true}", verify.Options{Function: "f", Prove: true}, verify.Failed},
		{"fn f(x:i64)->i64 requires{x<4}{x+1};fn post(x:i64,r:i64){r>x}", verify.Options{Function: "f", Ensures: "post"}, verify.Verified},
		{"fn f(x:i64)->i64 ensures(r){r>x}{x+1};fn pre(x:i64){x<4}", verify.Options{Function: "f", Requires: "pre"}, verify.Verified},
		{"fn requires(ensures:u8)->u8 {ensures}", verify.Options{Function: "requires"}, verify.Verified},
		{"fn f()->i64 requires{true} ensures(r){r==42}{42}", verify.Options{Function: "f"}, verify.Verified},
		{"fn f(x:Option[i64])->Option[i64] ensures(v){v==x}{x}", verify.Options{Function: "f"}, verify.Verified},
		{"fn f(x:u8)->u8 requires{x<255} ensures(v){v>x}{x+1}", verify.Options{Function: "f"}, verify.Verified},
	} {
		t.Run(tc.src, func(t *testing.T) { checkQuery(t, build(t, tc.src, tc.options), tc.want) })
	}
}

func TestContractDiagnostics(t *testing.T) {
	for _, tc := range []struct{ src, message string }{
		{"fn f(x:i64)->i64 requires{x}{x}", "Bool"},
		{"fn f(x:i64)->i64 ensures(r){r}{x}", "Bool"},
		{"fn f(x:i64)->i64 requires{r==x} ensures(r){true}{x}", "identifier not found: r"},
		{"fn f(x:i64)->i64 ensures(r){true}{r}", "identifier not found: r"},
		{"let r=1; fn f(x:i64)->i64 requires{x==r} ensures(r){true}{x}", "outside its parameters"},
		{"let r=true; fn f(x:i64)->i64 ensures(v){true && r}{x}", "outside its parameters"},
		{"fn g(){fn f(x:i64)->i64 requires{true}{x}; f(1)}", "top-level"},
	} {
		got := engine.AnalyzeTypes("bad.mk", tc.src).Diagnostics
		if len(got) != 1 || !strings.Contains(got[0].Message, tc.message) {
			t.Errorf("%s: %v", tc.src, got)
		}
	}
}

func TestContractDuplicateFlags(t *testing.T) {
	checked := engine.AnalyzeTypes("inc.mk", increment)
	for _, opts := range []verify.Options{{Function: "inc", Requires: "pre"}, {Function: "inc", Ensures: "post"}} {
		_, err := verify.Build(checked, opts)
		if err == nil || !strings.Contains(err.Error(), "duplicate --") {
			t.Errorf("missing conflict: %v", err)
		}
	}
}

func TestIncompleteContractProbesStayUnknown(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	notes := verify.ContractNotes(ctx, engine.AnalyzeTypes("inc.mk", increment), verify.Options{Function: "inc"}, nil)
	if len(notes) != 2 || strings.Count(strings.Join(notes, " "), "unknown") != 2 {
		t.Fatal(notes)
	}
}
