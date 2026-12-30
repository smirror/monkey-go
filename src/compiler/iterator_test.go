package compiler_test

import (
	"monkey-go/src/compiler"
	"monkey-go/src/engine"
	"monkey-go/src/vm"
	"testing"
)

func TestVMIteratorParity(t *testing.T) {
	for _, source := range []string{
		`range(1000000).iter().filter(fn(x){x>10}).take(3).collect()`,
		`let mut n=0; let it=[1,2,3].iter().map(fn(x){n+=1;x*2}); let before=n;let a=it.collect();let after=n;let b=it.collect();(before,a,after,b,n)`,
		`let mut n=0; for x in [1,2,3].iter().map(fn(x){n+=1;x}){break};n`,
		`let mut total=0; for (a,b) in [(20,22)].iter(){total+=a+b};total`,
		`let mut total=0; for (a,b) in {2:20,1:22}.entries(){total+=b};total`,
		`{2:20,1:22}.entries()`,
		`{2:20,1:22}.keys()`,
		`{2:20,1:22}.values()`,
		`(42,true).len()`,
		`[1,2,3].map(fn(x){x*2}).filter(fn(x){x>2})`,
		`[1].iter().map(fn(x){1/0}).take(0).collect()`,
		`[1,2].iter().map(fn(lazy x:i64)->i64{x+x}).collect()`,
		`[1,2].iter().map(fn(x){[x].iter().map(fn(y){y+1}).collect()[0]}).collect()`,
		`let it=[1,2].iter(); fn sum(xs:Iterator<i64>)->i64{let mut total=0;for x in xs{total+=x};total};sum(it)`,
	} {
		t.Run(source, func(t *testing.T) { assertDestructureParity(t, source) })
	}
}

func TestVMIteratorErrorParity(t *testing.T) {
	for _, source := range []string{
		`[1].iter().map(fn(x){x/0}).collect()`,
		`for x in [1].iter().map(fn(x){x/0}){}`,
		`[1].iter().take(-1)`,
	} {
		p, reports := compiler.Compile(engine.AnalyzeTypes("iterator.mk", source))
		if len(reports) != 0 {
			t.Fatal(reports)
		}
		got := vm.Run(p)
		want := engine.NewSession(engine.Options{Typed: true}).Execute("iterator.mk", source)
		if len(got.Diagnostics) != 1 || len(want.Diagnostics) != 1 {
			t.Fatal(got.Diagnostics, want.Diagnostics)
		}
		if got.Diagnostics[0].Kind != want.Diagnostics[0].Kind || got.Diagnostics[0].Message != want.Diagnostics[0].Message {
			t.Fatal(got.Diagnostics, want.Diagnostics)
		}
	}
}
