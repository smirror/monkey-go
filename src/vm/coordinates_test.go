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

func TestSliceGuard(t *testing.T) {
	m := &machine{}
	guard := bytecode.Instruction{Op: bytecode.SliceGuard, Arg: 9}
	if m.coordinateOperation(guard) == nil {
		t.Fatal("missing receiver")
	}
	m.stack = []object.Object{&object.Option{}}
	if err := m.coordinateOperation(guard); err != nil || m.pc != 9 {
		t.Fatal(err, m.pc)
	}
	m.stack[0], m.pc = &object.Array{}, 0
	if err := m.coordinateOperation(guard); err != nil || m.pc != 0 {
		t.Fatal(err, m.pc)
	}
}

func TestMatrixSliceOperands(t *testing.T) {
	zero, one := &object.Integer{}, &object.Integer{Value: 1}
	matrix, _ := object.NewMatrix(1, 1, []object.Object{one})
	args := []object.Object{matrix, zero, one, zero, one}
	if got := collectionValue("matrixSlice", args); got.Inspect() != "[1;]" {
		t.Fatal(got)
	}
	args[0] = zero
	if _, ok := matrixSliceValue(args).(*object.Error); !ok {
		t.Fatal("accepted integer receiver")
	}
	args[4] = matrix
	if _, ok := matrixSliceValue(args).(*object.Error); !ok {
		t.Fatal("accepted matrix bound")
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
