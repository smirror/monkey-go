package verify_test

import (
	"context"
	"monkey-go/src/engine"
	"monkey-go/src/verify"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestHashMapVerification(t *testing.T) {
	if _, err := exec.LookPath("z3"); err != nil {
		if os.Getenv("MONKEY_REQUIRE_Z3") == "1" {
			t.Fatal(err)
		}
		t.Skip("optional z3 executable not installed")
	}
	for _, tc := range []struct {
		name, source string
		want         verify.Status
		runtime      bool
	}{
		{"integer keys", "fn f(){let m={1:2,-3:4}; m.get(-3).unwrapOr(0)==4 && m[1]==2 && m[0]==none()}", verify.Verified, true},
		{"bool keys", "fn f(){let m={true:42,false:3}; m.get(true).unwrapOr(0)==42 && m.get(false).unwrapOr(0)==3}", verify.Verified, true},
		{"snapshot", "fn f(){let mut m={1:2}; let old=m; m[1]=9; m[2]=3; old[1]==2 && old[2]==none() && m[1]==9 && m[2]==3}", verify.Verified, true},
		{"nested", "fn f(){let mut m={1:[2,3]}; let old=m; m[1,0]+=4; m.get(1).unwrapOr([0])==[6,3] && old.get(1).unwrapOr([0])==[2,3]}", verify.Verified, true},
		{"missing intermediate", "fn f(){let mut m={1:[2]}; m[2,0]=3; true}", verify.Failed, true},
		{"missing compound", "fn f(){let mut m={1:2}; m[2]+=1; true}", verify.Failed, true},
		{"symbolic key lookup", "fn f(k:i64){let m={k:42}; m.get(k).unwrapOr(0)==42}", verify.Verified, false},
		{"symbolic key domain", "fn f(m:HashMap<u8,u8>,k:u8){match m.get(k){Option.None=>true,Option.Some(v)=>v<=255}}", verify.Verified, false},
		{"symbolic map reflexivity", "fn f(m:HashMap<Bool,i64>){m==m}", verify.Verified, false},
		{"empty", "fn f(){let m:HashMap<i64,i64>={}; m.get(0)==none()}", verify.Verified, true},
		{"stored none", "fn f(){let m:HashMap<i64,Option<i64>>={1:none()}; m.get(1).isSome() && !m.get(2).isSome()}", verify.Verified, true},
		{"signed zero", "fn f(){let a:HashMap<i64,f32>={1:0.0}; let b:HashMap<i64,f32>={1:-0.0}; a==b}", verify.Verified, true},
		{"duplicate winner", "fn f(){let m={1:2,1:3}; let n=m.get(1).unwrapOr(0); n==2 || n==3}", verify.Verified, true},
		{"symbolic last wins", "fn f(k:i64,j:i64){let m={k:2,j:3}; k!=j || m.get(k).unwrapOr(0)==3}", verify.Verified, false},
		{"duplicate last wins", "fn f(){let m={1:2,1:3}; m.get(1).unwrapOr(0)==3}", verify.Verified, true},
		{"duplicate unsafe pair", "fn f(){let m={1:2,1:1/0}; m.get(1).isSome()}", verify.Failed, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.runtime {
				got := engine.NewSession(engine.Options{Typed: true}).Execute("map.mk", tc.source+"; f()")
				if tc.want == verify.Failed {
					if len(got.Diagnostics) == 0 {
						t.Fatalf("expected interpreter diagnostic: %+v", got)
					}
				} else if len(got.Diagnostics) != 0 || got.Value == nil || got.Value.Inspect() != "true" {
					t.Fatalf("interpreter: %+v", got)
				}
			}
			q := build(t, tc.source, verify.Options{Function: "f", Prove: true, MaxLoopIterations: 3})
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			got, err := verify.Solve(ctx, q)
			if err != nil || got.Status != tc.want {
				t.Fatalf("got %+v %v; want %s\n%s", got, err, tc.want, q.Script())
			}
		})
	}
}

func TestOrderedHashQueryWithoutSolver(t *testing.T) {
	q := build(t, "fn f(k:i64){let h={k:1,k:42};h.get(k).unwrapOr(0)==42}", verify.Options{Function: "f", Prove: true})
	script := q.Script()
	if strings.Count(script, "(store ") != 2 || strings.Contains(script, "(declare-const mr") {
		t.Fatalf("literal did not use sequential stores: %s", script)
	}
}

func TestHashMapValueMethods(t *testing.T) {
	for source, want := range map[string]verify.Status{
		`fn f(m:{i64:i64?}, k:i64){m.contains(k)==m.get(k).isSome()}`: verify.Verified,
		`fn f(m:{i64:i64?}, k:i64, j:i64){
			let u=m.remove(k)
			!u.contains(k) && (k==j || u.get(j)==m.get(j))
		}`: verify.Verified,
		`fn f(a:{i64:i64?},b:{i64:i64?},k:i64){
			let c=a.merge(b)
			if b.contains(k){c.get(k)==b.get(k)}else{c.get(k)==a.get(k)}
		}`: verify.Verified,
		`fn f(a:{String:i64?}){a.merge({"x":none()}).get("x")==some(none())}`: verify.Verified,
		`fn f(a:{Bool:i64},b:{Bool:i64}){a.merge(b)==b.merge(a)}`:             verify.Failed,
		`fn f(x:i64){{0:1}.merge({0:1/x}).contains(0)}`:                       verify.Failed,
	} {
		t.Run(source, func(t *testing.T) {
			checkQuery(t, build(t, source, verify.Options{Function: "f", Prove: true}), want)
		})
	}
}
