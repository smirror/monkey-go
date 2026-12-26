package vm

import (
	"monkey-go/src/bytecode"
	"monkey-go/src/compiler"
	"monkey-go/src/engine"
	"monkey-go/src/object"
	"testing"
)

func TestInvalidCoordinateState(t *testing.T) {
	for _, ins := range []bytecode.Instruction{
		{Op: bytecode.IndexStart, Arg: 1},
		{Op: bytecode.IndexGuard, Arg: 1},
		{Op: bytecode.IndexAdvance},
		{Op: bytecode.UpdateDense, Arg: 2},
	} {
		m := &machine{}
		if err := m.coordinateOperation(ins); err == nil {
			t.Fatal(ins)
		}
		m.stack = []object.Object{&object.Integer{}, &object.Integer{}}
		if ins.Op != bytecode.IndexStart && m.coordinateOperation(ins) == nil {
			t.Fatal(ins)
		}
	}
}

func TestCoordinateUpdateErrors(t *testing.T) {
	for _, source := range []string{
		"let mut a=[1;];a[2,1/0]=0",
		"let mut a:Tensor<i64>=[1];a[1/0,0]=0",
		"let mut a=Tensor.zeros<i64>([1,1,1]);a[0,2,1/0]=0",
	} {
		p, reports := compiler.Compile(engine.AnalyzeTypes("update.mk", source))
		if len(reports) != 0 {
			t.Fatal(reports)
		}
		got := Run(p)
		if len(got.Diagnostics) != 1 {
			t.Fatal(got)
		}
		want := engine.NewSession(engine.Options{Typed: true}).Execute("update.mk", source)
		if got.Diagnostics[0].Message != want.Diagnostics[0].Message {
			t.Fatal(got.Diagnostics)
		}
	}
}
