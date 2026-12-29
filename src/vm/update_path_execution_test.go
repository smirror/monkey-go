package vm

import (
	"testing"

	"monkey-go/src/compiler"
	"monkey-go/src/engine"
	"monkey-go/src/object"
)

func TestRebuildMixedPathsWithoutMutatingAliases(t *testing.T) {
	for _, source := range []string{
		`struct P{x:i64};let mut a=[P{x:20}];let old=a;a[0].x+=22;(a,old)`,
		`struct P{a:Array<i64>};let mut p=P{a:[20]};let old=p;p.a[-1]+=22;(p,old)`,
		`let mut h:HashMap<String,i64>={};h["x"]=40;let old=h;h["x"]+=2;(h,old)`,
		`let mut a=[20,1];fn rhs(){a=[100,100];22};a[0]+=rhs();a`,
	} {
		t.Run(source, func(t *testing.T) {
			p, reports := compiler.Compile(engine.AnalyzeTypes("path.mk", source))
			if len(reports) != 0 {
				t.Fatal(reports)
			}
			got := Run(p)
			want := engine.NewSession(engine.Options{Typed: true}).Execute("path.mk", source)
			if len(got.Diagnostics)+len(want.Diagnostics) != 0 {
				t.Fatal(got.Diagnostics, want.Diagnostics)
			}
			if got.Value.Inspect() != want.Value.Inspect() {
				t.Fatal(got.Value.Inspect(), want.Value.Inspect())
			}
		})
	}
}

func TestRejectBrokenUpdatePaths(t *testing.T) {
	var m machine
	for _, step := range []func() *object.Error{
		func() *object.Error { return m.beginUpdate(0) },
		func() *object.Error { return m.updateField(0) },
		func() *object.Error { return m.updateIndex(false) },
		func() *object.Error { return m.commitUpdate(0) },
		func() *object.Error { return m.appendUpdate(&object.Unit{}, nil, nil) },
	} {
		if step() == nil {
			t.Fatal("missing update operands accepted")
		}
	}
	var path updateSnapshot
	if _, err := path.rebuild(&object.Unit{}); err == nil {
		t.Fatal("empty path accepted")
	}
	for _, bad := range []object.Object{nil, invalid("bad leaf")} {
		path.replace = []func(object.Object) object.Object{
			func(object.Object) object.Object { t.Fatal("rebuilt parent after failure"); return nil },
			func(object.Object) object.Object { return bad },
		}
		if _, err := path.rebuild(&object.Unit{}); err == nil {
			t.Fatal("failed replacement accepted")
		}
	}
}

func TestNaturalShapeFailureAtRecordInstructions(t *testing.T) {
	const decl = `struct Vec<const N>{data:Array<i64> shape(N)};`
	for _, source := range []string{
		`Vec<0>{data:[1]}`,
		`let mut v=Vec<0>{data:[]}; v.data=[1]`,
		`let mut vs=[Vec<0>{data:[]}]; vs[0].data=[1]`,
	} {
		p, reports := compiler.Compile(engine.AnalyzeTypes("shape.mk", decl+source))
		if len(reports) != 0 {
			t.Fatal(reports)
		}
		got := Run(p)
		if len(got.Diagnostics) != 1 || got.Diagnostics[0].Message != "shape mismatch for Vec.data: got [1], want [0]" {
			t.Fatal(source, got.Diagnostics)
		}
	}
}
