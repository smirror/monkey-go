package verify_test

import (
	"context"
	"monkey-go/src/engine"
	"monkey-go/src/verify"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestConcreteConstraintWitnessVerification(t *testing.T) {
	if _, err := exec.LookPath("z3"); err != nil {
		if os.Getenv("MONKEY_REQUIRE_Z3") == "1" {
			t.Fatal(err)
		}
		t.Skip("optional z3 executable not installed")
	}
	for _, tc := range []struct {
		name, source string
		want         verify.Status
	}{
		{"local witness", `interface Reader{read(self)->i64};struct N{x:i64};impl N:Reader{read(self){self.x}};fn read<T:Reader>(x:T)->i64{x.read()};fn f(x:N){read(x)==x.x}`, verify.Verified},
		{"nested rigid entailment", `interface Reader{read(self)->i64};struct N{x:i64};impl N:Reader{read(self){self.x}};fn read<T:Reader>(x:T)->i64{x.read()};fn relay<T:Reader>(x:T)->i64{read(x)};fn f(x:N){relay(x)==x.x}`, verify.Verified},
		{"generic receiver witness", `interface Reader{read(self)->i64};struct Box<T>{value:T};impl<T> Box<T>:Reader{read(self){42}};fn read<T:Reader>(x:T)->i64{x.read()};fn f(x:Box<Bool>){read(x)==42}`, verify.Verified},
		{"false property", `interface Reader{read(self)->i64};struct N{x:i64};impl N:Reader{read(self){self.x}};fn read<T:Reader>(x:T)->i64{x.read()};fn f(x:N){read(x)!=x.x}`, verify.Failed},
		{"overflow", `interface Reader{read(self)->u8};struct N{x:u8};impl N:Reader{read(self){self.x+1}};fn read<T:Reader>(x:T)->u8{x.read()};fn f(x:N){read(x)==read(x)}`, verify.Failed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := build(t, tc.source, verify.Options{Function: "f", Prove: true})
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			r, err := verify.Solve(ctx, q)
			if err != nil || r.Status != tc.want {
				t.Fatalf("got %+v, %v; want %s\n%s", r, err, tc.want, q.Script())
			}
		})
	}
}

func TestConstraintVerificationRequiresEvidence(t *testing.T) {
	source := `interface Reader{read(self)->i64};struct N{x:i64};impl N:Reader{read(self){self.x}};fn read<T:Reader>(x:T)->i64{x.read()};fn f(x:N){read(x)==x.x}`
	checked := engine.AnalyzeTypes("constraint.mk", source)
	if len(checked.Diagnostics) != 0 {
		t.Fatal(checked.Diagnostics)
	}
	checked.Analysis.ConstraintWitnesses = nil
	if _, err := verify.Build(checked, verify.Options{Function: "f", Prove: true}); err == nil {
		t.Fatal("missing checked witness accepted")
	}
}
