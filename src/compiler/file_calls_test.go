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
	ops := fileInstructions(t, p)
	if len(ops) != 2 {
		t.Fatal(ops)
	}
	if ops[0] != bytecode.WriteFile || ops[1] != bytecode.ReadFile {
		t.Fatal(ops)
	}
}

func fileInstructions(t *testing.T, p *bytecode.Program) []bytecode.Opcode {
	t.Helper()
	var ops []bytecode.Opcode
	for pc := 0; pc < len(p.Code)/bytecode.InstructionWidth; pc++ {
		inst, err := bytecode.Decode(p.Code, pc)
		if err != nil {
			t.Fatal(err)
		}
		switch inst.Op {
		case bytecode.ReadFile, bytecode.WriteFile, bytecode.ReadBytes, bytecode.WriteBytes:
			ops = append(ops, inst.Op)
		}
	}
	return ops
}

func TestPrivateByteCalls(t *testing.T) {
	analysis := engine.NewTypeSession()
	checked := analysis.Analyze("test.mk", `let fs=import("std:fs");fs.readBytes("a")`)
	if len(checked.Diagnostics) != 0 {
		t.Fatal(checked.Diagnostics)
	}
	var c Session
	program, reports := c.CompileWithModules(checked, analysis.CheckedModules())
	if len(reports) != 0 {
		t.Fatal(reports)
	}
	seen := map[bytecode.Opcode]int{}
	for _, op := range fileInstructions(t, program) {
		seen[op]++
	}
	if seen[bytecode.ReadBytes] != 1 || seen[bytecode.WriteBytes] != 1 {
		t.Fatal(seen)
	}
	for _, name := range []string{"fsReadBytes", "fsWriteBytes"} {
		if _, ok := bytecode.BuiltinOperand(name); ok {
			t.Fatal("capability in value table", name)
		}
	}
}
