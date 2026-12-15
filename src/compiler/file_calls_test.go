package compiler

import (
	"testing"

	"monkey-go/src/bytecode"
	"monkey-go/src/engine"
)

func TestFileCallsHaveFixedStackArity(t *testing.T) {
	checked := engine.AnalyzeTypes("files.mk", `write_file("data","ok");read_file("data")`)
	p, reports := Compile(checked)
	if len(reports) != 0 {
		t.Fatal(reports)
	}
	var ops []bytecode.Opcode
	for pc := 0; pc < len(p.Code)/bytecode.InstructionWidth; pc++ {
		inst, err := bytecode.Decode(p.Code, pc)
		if err != nil {
			t.Fatal(err)
		}
		if inst.Op == bytecode.ReadFile || inst.Op == bytecode.WriteFile {
			ops = append(ops, inst.Op)
		}
	}
	if len(ops) != 2 {
		t.Fatal(ops)
	}
	if ops[0] != bytecode.WriteFile || ops[1] != bytecode.ReadFile {
		t.Fatal(ops)
	}
}
