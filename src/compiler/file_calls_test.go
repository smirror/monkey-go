package compiler

import (
	"maps"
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
	ops := sessionInstructions(t, p)
	if len(ops) != 2 {
		t.Fatal(ops)
	}
	if ops[0] != bytecode.WriteFile || ops[1] != bytecode.ReadFile {
		t.Fatal(ops)
	}
}

func sessionInstructions(t *testing.T, p *bytecode.Program) []bytecode.Opcode {
	t.Helper()
	var ops []bytecode.Opcode
	for pc := 0; pc < len(p.Code)/bytecode.InstructionWidth; pc++ {
		inst, err := bytecode.Decode(p.Code, pc)
		if err != nil {
			t.Fatal(err)
		}
		switch inst.Op {
		case bytecode.ReadFile, bytecode.WriteFile, bytecode.ReadBytes, bytecode.WriteBytes, bytecode.HostCallI64:
			ops = append(ops, inst.Op)
		}
	}
	return ops
}

func TestPrivateSessionCalls(t *testing.T) {
	analysis := engine.NewTypeSession()
	checked := analysis.Analyze("test.mk", `import std.fs as fs;fs.readBytes("a");import std.host as host;host.callI64("echo",42)`)
	if len(checked.Diagnostics) != 0 {
		t.Fatal(checked.Diagnostics)
	}
	var c Session
	program, reports := c.CompileWithModules(checked, analysis.CheckedModules())
	if len(reports) != 0 {
		t.Fatal(reports)
	}
	seen := map[bytecode.Opcode]int{}
	for _, op := range sessionInstructions(t, program) {
		seen[op]++
	}
	want := map[bytecode.Opcode]int{bytecode.ReadBytes: 1, bytecode.WriteBytes: 1, bytecode.HostCallI64: 1}
	if !maps.Equal(seen, want) {
		t.Fatal(seen)
	}
	for _, name := range []string{"fsReadBytes", "fsWriteBytes", "hostCallI64"} {
		if _, ok := bytecode.BuiltinOperand(name); ok {
			t.Fatal("capability in value table", name)
		}
	}
}
