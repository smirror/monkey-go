package compiler_test

import (
	"monkey-go/src/compiler"
	"monkey-go/src/engine"
	"monkey-go/src/vm"
	"testing"
)

func TestVMMixedAssignmentPaths(t *testing.T) {
	for _, source := range []string{
		`let mut a=[20,1];let old=a;a[0]+=22;(a,old)`,
		`let mut a=[1,20];a[-1]+=22;a[1]`,
		`let mut h:HashMap<String,i64>={};h["x"]=40;h["x"]+=2;h["x"]`,
		`struct P{a:Array<i64>};let mut p=P{a:[20]};let old=p;p.a[0]+=22;(p.a[0],old.a[0])`,
		`struct P{h:HashMap<String,i64>};let mut p=P{h:{"x":20}};p.h["x"]+=22;p.h["x"]`,
		`let mut a=[20,1];fn rhs(){a=[100,100];22};a[0]+=rhs();a`,
		`let mut n=0;let mut a=[20];fn index(){n+=1;0};a[index()]+=22;(a,n)`,
		`let mut a=[20];let f=fn(){a[0]+=22};f();a`,
	} {
		t.Run(source, func(t *testing.T) { assertDestructureParity(t, source) })
	}
}

// Independent checks allocate distinct nominal descriptors. Compare the
// complete observable container values, rather than nominal IDs from
// unrelated analyses (or an unsafe read of an optional index).
func TestVMMixedNominalAssignmentPaths(t *testing.T) {
	for _, source := range []string{
		`struct P{x:i64};let mut a=[P{x:20}];let old=a;a[0].x+=22;(a,old)`,
		`struct P{x:i64};let mut h={"x":P{x:20}};h["x"].x+=22;h`,
	} {
		t.Run(source, func(t *testing.T) {
			checked := engine.AnalyzeTypes("update.mk", source)
			if len(checked.Diagnostics) != 0 {
				t.Fatal(checked.Diagnostics)
			}
			p, reports := compiler.Compile(checked)
			if len(reports) != 0 {
				t.Fatal(reports)
			}
			got := vm.Run(p)
			want := engine.NewSession(engine.Options{Typed: true}).Execute("update.mk", source)
			if len(got.Diagnostics) != 0 || len(want.Diagnostics) != 0 {
				t.Fatal(got.Diagnostics, want.Diagnostics)
			}
			if got.Value.Inspect() != want.Value.Inspect() {
				t.Fatal(got.Value.Inspect(), want.Value.Inspect())
			}
		})
	}
}
