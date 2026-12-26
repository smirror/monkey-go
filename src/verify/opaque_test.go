package verify_test

import (
	"context"
	"monkey-go/src/verify"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestDefinedTextAndIdentity(t *testing.T) {
	for _, tc := range []struct {
		source string
		want   verify.Status
	}{
		{`type Name=String;fn f(x:Name){x+""==x}`, verify.Verified},
		{`type Name=String;type ID=Name;fn f(x:ID){String(Name(x+"猿"))==String(Name(x))+"猿"}`, verify.Verified},
		{`type Name=String;fn f(){Name("💠")+Name("あ")==Name("💠あ")}`, verify.Verified},
		{`type Name=String;fn f(){Name("a\") (check-sat) ;")!=Name("a")}`, verify.Verified},
		{`type Name=String;fn f(x:Name){x==""}`, verify.Failed},
		{`type Name=String;fn f(){let m:HashMap<Name,i64>={"a":1,"a":2};m.get("a").unwrapOr(0)==2}`, verify.Verified},
		{`type A=String;type B=String;fn f(){ {A("a"):1}!={B("a"):1} }`, verify.Verified},
		{`alias Raw=fn(i64)->i64;type Job=Raw;fn f(x:Job){Job(Raw(x))==x}`, verify.Verified},
		{`alias Raw=fn(i64)->i64;type Job=Raw;fn f(x:Job,y:Job){x==y}`, verify.Failed},
		{`alias Items=Iterator<i64>;type Wrapped=Items;fn f(x:Wrapped){Wrapped(Items(x))==x}`, verify.Verified},
	} {
		t.Run(tc.source, func(t *testing.T) {
			q := build(t, tc.source, verify.Options{Function: "f", Prove: true})
			checkQuery(t, q, tc.want)
		})
	}
}

func checkQuery(t *testing.T, q verify.Query, want verify.Status) {
	t.Helper()
	if _, err := exec.LookPath("z3"); err != nil {
		if os.Getenv("MONKEY_REQUIRE_Z3") == "1" {
			t.Fatal(err)
		}
		t.Skip("query built, optional z3 executable not installed")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	got, err := verify.Solve(ctx, q)
	if err != nil || got.Status != want {
		t.Fatalf("got %+v %v, want %s\n%s", got, err, want, q.Script())
	}
}
