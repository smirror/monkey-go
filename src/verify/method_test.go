package verify_test

import (
	"context"
	"monkey-go/src/verify"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestCheckedLocalMethodVerification(t *testing.T) {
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
		{"closed", `struct N{x:i64};method N.get(self)->i64{self.x};fn f(x:N){x.get()==x.x}`, verify.Verified},
		{"generic receiver", `struct Box<T>{value:T};method<T> Box<T>.get(self)->T{self.value};fn f(x:Box<i64>){x.get()==x.value}`, verify.Verified},
		{"method binder", `struct N{x:i64};method N.id<T>(self,x:T)->T{x};fn f(x:N,y:u8){x.id<u8>(y)==y}`, verify.Verified},
		{"inferred binder", `struct N{x:i64};method N.id<T>(self,x:T)->T{x};fn f(x:N,y:u8){x.id(y)==y}`, verify.Verified},
		{"impl", `interface Reader{read(self)->i64};struct N{x:i64};impl N:Reader{read(self){self.x}};fn f(x:N){x.read()==x.x}`, verify.Verified},
		{"counterexample", `struct Box<T>{value:T};method<T> Box<T>.get(self)->T{self.value};fn f(x:Box<i64>){x.get()!=x.value}`, verify.Failed},
		{"overflow", `struct N{x:u8};method N.inc(self)->u8{self.x+1};fn f(x:N){x.inc()==x.inc()}`, verify.Failed},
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
