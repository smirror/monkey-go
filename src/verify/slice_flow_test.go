package verify_test

import (
	"monkey-go/src/engine"
	"monkey-go/src/verify"
	"monkey-go/src/vm"
	"monkey-go/src/vmrepl"
	"testing"
)

func TestIndexedSlicePropagation(t *testing.T) {
	const prefix = `fn g(row:i64,i:Option<i64>)->Option<Array<i64>>{let a=[[1]][row][i?:1/0];some([1])};fn f(){`
	for _, tc := range []struct {
		src   string
		fault bool
	}{
		{`fn g(i:Option<i64>)->Option<Array<i64>>{let a=[[1]][0][i?:];some([1])};fn f(){g(none())==none() && g(some(0))==some([1])}`, false},
		{prefix + `g(1,none())==some([1]) && g(0,none())==none() && g(-1,none())==none()}`, false},
		{prefix + `g(0,some(0))==some([1])}`, true},
		{`fn g(i:i64)->Option<i64>{let a=[[1]][i][none()?:1/0];some(7)};fn f(){g(0)==none() && g(2)==some(7)}`, false},
		{`fn g()->Option<i64>{let a=[1][none()?:1/0];some(7)};fn f(){g()==none()}`, false},
		{`fn g()->Option<i64>{let a=[[1]][0][1/0:none()?];some(7)};fn f(){g()==none()}`, true},
		{`fn g(i:Option<i64>)->Option<i64>{let a=[[1]][2][i?:];some(1/0)};fn f(){g(none())==none()}`, true},
		{`fn g(i:Option<i64>)->Option<i64>{let a=[[1]][2][i?:];some(i?)};fn f(){g(none())==none() && g(some(1))==some(1)}`, false},
	} {
		t.Run(tc.src, func(t *testing.T) {
			program := tc.src + `;f()`
			interp := engine.NewSession(engine.Options{Typed: true}).Execute("slice.mk", program)
			compiled := vmrepl.NewSession(vm.Options{}).Execute("slice.mk", program)
			for _, r := range []engine.Result{interp, compiled} {
				checkSliceResult(t, r, tc.fault)
			}
			want := verify.Verified
			if tc.fault {
				want = verify.Failed
			}
			checkQuery(t, build(t, tc.src, verify.Options{Function: "f", Prove: true}), want)
		})
	}
}

func checkSliceResult(t *testing.T, r engine.Result, fault bool) {
	t.Helper()
	if fault {
		if len(r.Diagnostics) == 0 {
			t.Fatal("missed division by zero")
		}
		return
	}
	if len(r.Diagnostics) != 0 || r.Value == nil {
		t.Fatal(r.Diagnostics)
	}
	if r.Value.Inspect() != "true" {
		t.Fatal(r.Value.Inspect())
	}
}

func TestSliceHitControlsExit(t *testing.T) {
	q := build(t, `fn f(row:i64,i:Option<i64>)->Option<Array<i64>> ensures(r){r.isSome()==((row!=0 && row != -1) || i.isSome())}{let a=[[1]][row][i?:];some([1])}`, verify.Options{Function: "f"})
	checkQuery(t, q, verify.Verified)
}
