package compiler_test

import (
	"monkey-go/src/compiler"
	"monkey-go/src/engine"
	"monkey-go/src/vm"
	"testing"
)

func TestTupleBytecodeParity(t *testing.T) {
	for _, source := range []string{
		`()`,
		`(42,)`,
		`(42,"text",true)`,
		`((1,true),[2,3])`,
		`let a=(20,22); a[0]+a[1]`,
		`let a=(42,"text"); a[-1]`,
		`let a=(42,"text"); a[5]`,
		`let a=(42,"text"); let i=1; a[i]`,
		`(1,true)==(1,true)`,
		`(1,true)!=(2,true)`,
		`let mut n=0; let a=(n+=1,n+=1); (a,n)`,
		`let a=(20,22); let b=(1,2); (a,b)`,
		`fn pair(x:i64)->Tuple<i64,Bool>{(x,true)}; pair(42)`,
		`fn id<T>(x:T)->T{x}; id((42,true))`,
		`const x=(6*7,true); x`,
		`let mut sum=0; for p in [(1,2),(3,4)] {sum+=p[0]+p[1]}; sum`,
	} {
		t.Run(source, func(t *testing.T) {
			program, reports := compiler.Compile(engine.AnalyzeTypes("tuple.mk", source))
			if len(reports) != 0 {
				t.Fatal(reports)
			}
			got := vm.Run(program)
			want := engine.NewSession(engine.Options{Typed:true}).Execute("tuple.mk", source)
			if len(got.Diagnostics) != 0 || len(want.Diagnostics) != 0 {
				t.Fatal(got.Diagnostics, want.Diagnostics)
			}
			assertSameValue(t, got.Value, want.Value)
		})
	}
}

func TestTupleBytecodeErrorParity(t *testing.T) {
	source := `(1, 1/0, 3)`
	program, reports := compiler.Compile(engine.AnalyzeTypes("tuple.mk", source))
	if len(reports) != 0 {
		t.Fatal(reports)
	}
	got := vm.Run(program)
	want := engine.NewSession(engine.Options{Typed:true}).Execute("tuple.mk", source)
	if len(got.Diagnostics) != 1 || len(want.Diagnostics) != 1 {
		t.Fatal(got.Diagnostics, want.Diagnostics)
	}
	a, b := got.Diagnostics[0], want.Diagnostics[0]
	if a.Message != b.Message {
		t.Fatal(got.Diagnostics, want.Diagnostics)
	}
	if a.Kind != b.Kind {
		t.Fatal(got.Diagnostics, want.Diagnostics)
	}
	if a.Span.Start != b.Span.Start {
		t.Fatal(got.Diagnostics, want.Diagnostics)
	}
}
