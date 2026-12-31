package vm

import (
	"monkey-go/src/bytecode"
	"monkey-go/src/compiler"
	"monkey-go/src/engine"
	"testing"
)

func TestMixedUpdateErrorsBeforeRHS(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{`let mut a=[1];a[9]=1/0`, "array update index out of range"},
		{`let mut h:HashMap<String,i64>={};h["x"]+=1/0`, "missing HashMap key"},
		{`struct P{x:i64};let mut a=[P{x:1}];a[9].x=1/0`, "array update index out of range"},
	} {
		p, reports := compiler.Compile(engine.AnalyzeTypes("update.mk", tc.source))
		if len(reports) != 0 {
			t.Fatal(reports)
		}
		assertVMFailure(t, p, tc.want)
	}
}

func TestMixedUpdateMalformedOperands(t *testing.T) {
	p := programForTest(t, bytecode.Instruction{Op: bytecode.UpdateBegin, Arg: 2}, bytecode.Instruction{Op: bytecode.Halt})
	assertVMFailure(t, p, "slot out of bounds")
	p = programForTest(t, bytecode.Instruction{Op: bytecode.UpdateIndex, Arg: 2}, bytecode.Instruction{Op: bytecode.Halt})
	assertVMFailure(t, p, "insertion flag")
	p = programForTest(t, bytecode.Instruction{Op: bytecode.UpdateCommit}, bytecode.Instruction{Op: bytecode.Halt})
	assertVMFailure(t, p, "stack underflow")
}
