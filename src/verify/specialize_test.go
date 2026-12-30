package verify_test

import (
	"context"
	"monkey-go/src/verify"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestSpecializedGenericAndConversion(t *testing.T) {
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
		{"inferred", "fn id<T>(x:T)->T{x}; fn f(x:i64){id(x)==x}", verify.Verified},
		{"explicit", "fn id<T>(x:T)->T{x}; fn f(x:u8,y:f32){id<u8>(x)==x && id<f32>(y)==y}", verify.Verified},
		{"nested", "fn id<T>(x:T)->T{x}; fn twice<T>(x:T)->T{id(id(x))}; fn f(x:i64){twice(x)==x}", verify.Verified},
		{"array", "fn identity<T>(x:Array<T>)->Array<T>{x}; fn f(x:Array<i64>){identity(x).len()==x.len()}", verify.Verified},
		{"false generic property", "fn id<T>(x:T)->T{x}; fn f(x:i64){id(x)!=x}", verify.Failed},
		{"truncation", "fn f(){i64(-1.9)==-1}", verify.Verified},
		{"unsigned fractional", "fn f(){u8(-0.9)==0}", verify.Verified},
		{"negative overflow", "fn f(){u8(-1.1)==0}", verify.Failed},
		{"width overflow", "fn f(){u8(256)==0}", verify.Failed},
		{"i64 overflow", "fn f(){i64(9223372036854775808.0)==0}", verify.Failed},
		{"bool conversion", "fn f(){int(true)==1}", verify.Verified},
		{"f32 rounding", "fn f(){f32(16777217)==16777216}", verify.Verified},
		{"f64 rounding", "fn f(){float(i64(9007199254740993))==9007199254740992.0}", verify.Verified},
		{"float overflow", "fn f(){let x:u128=340282366920938463463374607431768211455; f32(x)==0.0}", verify.Failed},
		{"shadowed conversion", "fn float(x:i64){x}; fn f(x:i64){float(x)==x}", verify.Verified},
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
