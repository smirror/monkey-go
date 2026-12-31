package verify_test

import (
	"monkey-go/src/engine"
	"monkey-go/src/verify"
	"monkey-go/src/vm"
	"monkey-go/src/vmrepl"
	"testing"
)

var matrixRowCases = []struct {
	claim string
	want  verify.Status
}{
	{`[[1,2],[3,4]].toMatrix()==ok([1,2;3,4])`, verify.Verified},
	{`[[1,2],[3,4]].toMatrix()==ok([1,3;2,4])`, verify.Failed},
	{`[[1],[2,3]].toMatrix().errorValue()==some("matrix requires rectangular rows")`, verify.Verified},
	{`[[1,2],[3]].toMatrix().isOk()`, verify.Failed},
	{`let a:Array<Array<i64>>=[];a.toMatrix().unwrapOr([1;]).shape()==[0,0]`, verify.Verified},
	{`let a:Array<Array<i64>>=[[],[]];a.toMatrix().unwrapOr([1;]).shape()==[2,0]`, verify.Verified},
	{`let a:Array<Array<Option<i64>>>=[[none(),some(1)]];a.toMatrix().isOk()`, verify.Verified},
}

func TestMatrixFromRows(t *testing.T) {
	for _, tc := range matrixRowCases {
		t.Run(tc.claim, func(t *testing.T) {
			src := `fn f(){` + tc.claim + `}`
			program := src + `;f()`
			checkRowsRuntime(t, engine.NewSession(engine.Options{Typed: true}).Execute("rows.mk", program), tc.want)
			checkRowsRuntime(t, vmrepl.NewSession(vm.Options{}).Execute("rows.mk", program), tc.want)
			checkQuery(t, build(t, src, verify.Options{Function: "f", Prove: true}), tc.want)
		})
	}
}

func checkRowsRuntime(t *testing.T, r engine.Result, want verify.Status) {
	t.Helper()
	if len(r.Diagnostics) != 0 || r.Value == nil {
		t.Fatal(r.Diagnostics)
	}
	expect := "true"
	if want == verify.Failed {
		expect = "false"
	}
	if r.Value.Inspect() != expect {
		t.Fatalf("got %s, want %s", r.Value.Inspect(), expect)
	}
}

func TestSymbolicMatrixRows(t *testing.T) {
	for _, tc := range []struct {
		src  string
		want verify.Status
	}{
		{`fn f(a:Array<i64>,b:Array<i64>){a.len()>4611686018427387903 || [a,b].toMatrix().isOk()==(a.len()==b.len())}`, verify.Verified},
		{`fn f(a:Array<Array<i64>>){a.len()!=0 || a.toMatrix().isOk()}`, verify.Verified},
		{`fn f(){[[1/0],[1,2]].toMatrix().isOk()==false}`, verify.Failed},
	} {
		t.Run(tc.src, func(t *testing.T) {
			checkQuery(t, build(t, tc.src, verify.Options{Function: "f", Prove: true}), tc.want)
		})
	}
}
