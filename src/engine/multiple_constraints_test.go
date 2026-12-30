package engine

import "testing"

func TestMultipleBoundsAcrossModules(t *testing.T) {
	files := memoryModules{"lib.mk": `interface Reader{read(self)->i64}; interface Writer{write(self)->i64}; struct P{x:i64}; impl P:Reader{read(self){self.x}}; impl P:Writer{write(self){self.x+1}}; fn make()->P{P{x:20}}; {"Reader":Reader,"Writer":Writer,"P":P,"make":make}`}
	s := NewSession(Options{Typed: true, Modules: ModuleOptions{Source: files}})
	executeTypedWant(t, s, `import lib as lib; fn both<T:lib.Reader + lib.Writer>(x:T)->i64{x.read()+x.write()}; both(lib.make())`, "41")
	executeTypedWant(t, s, `let f:fn<U:lib.Writer + lib.Reader>(U)->i64=both; f(lib.make())`, "41")
}
