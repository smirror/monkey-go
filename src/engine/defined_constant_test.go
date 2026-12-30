package engine

import "testing"

func TestDefinedConstantsAcrossSubmissions(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, `type Count u8;const a:Count=20;const b=Count(22);const total=a+b;total`, "Count(42)")
	executeTypedWant(t, s, `const raw=u8(total);raw`, "42")
	executeTypedWant(t, s, `const xs:Array<Count>=[a,b];let mut ys=xs;ys[0]=1;(xs,ys)`, "([Count(20), Count(22)], [Count(1), Count(22)])")
	executeTypedWant(t, s, `type Label String;type Safe Label;const x:Safe="a";const y=Safe("b");const z=x+y;(z,string(Label(z)))`, "(Safe(Label(ab)), ab)")
	executeTypedWant(t, s, `type Flag Bool;const f:Flag=true;const g=Bool(f);const n=if g{1}else{1/0};n`, "1")
	typedFailureWant(t, s, `const total=Count(255)+1`, "constant evaluation: integer overflow")
	executeTypedWant(t, s, "total", "Count(42)")
}
func TestDefinedConstantModuleExport(t *testing.T) {
	s := NewSession(Options{Typed: true, Modules: ModuleOptions{Source: memoryModules{
		"lib.mk": `type Id u8;const X:Id=42;{"Id":Id,"x":X}`,
	}}})
	executeTypedWant(t, s, `import lib as lib;const n=lib.Id(21);(lib.x,n)`, "(Id(42), Id(21))")
}
