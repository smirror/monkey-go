package vm

import (
	"bytes"
	"monkey-go/src/bytecode"
	"monkey-go/src/compiler"
	"monkey-go/src/engine"
	"monkey-go/src/programio"
	"strings"
	"testing"
)

func TestVMProgramInput(t *testing.T) {
	p, reports := compiler.Compile(engine.AnalyzeTypes("input.mk", `(input("name: "),input(),input())`))
	if len(reports) != 0 {
		t.Fatal(reports)
	}
	var out bytes.Buffer
	result := RunWithOptions(p, Options{Stdout: &out, Stdin: programio.NewLines(strings.NewReader("日本\r\n\n"))})
	if len(result.Diagnostics) != 0 {
		t.Fatal(result.Diagnostics)
	}
	if result.Value.Inspect() != "(Ok(Some(日本)), Ok(Some()), Ok(None))" {
		t.Fatal(result.Value)
	}
	if out.String() != "name: " {
		t.Fatal(out.String())
	}
}

func TestVMInputDenied(t *testing.T) {
	p, reports := compiler.Compile(engine.AnalyzeTypes("input.mk", "input()"))
	if len(reports) != 0 {
		t.Fatal(reports)
	}
	result := Run(p)
	if len(result.Diagnostics) != 0 {
		t.Fatal(result.Diagnostics)
	}
	if result.Value.Inspect() != "Err(input_unavailable)" {
		t.Fatal(result.Value)
	}
}

func TestVMInvalidInputInstruction(t *testing.T) {
	p := programForTest(t, bytecode.Instruction{Op: bytecode.Input, Arg: 2}, bytecode.Instruction{Op: bytecode.Halt})
	assertVMFailure(t, p, "invalid input arity")
	p = programForTest(t, bytecode.Instruction{Op: bytecode.Input, Arg: 1}, bytecode.Instruction{Op: bytecode.Halt})
	assertVMFailure(t, p, "stack underflow")
}
func TestVMStream(t *testing.T) {
	p, reports := compiler.Compile(engine.AnalyzeTypes("stream.mk", `let s=input_stream().map(fn(x){x.len()}).take(1); (s.next(),s.close(),input())`))
	if len(reports) != 0 {
		t.Fatal(reports)
	}
	result := RunWithOptions(p, Options{Stdin: programio.NewLines(strings.NewReader("abc\nnext"))})
	if len(result.Diagnostics) != 0 {
		t.Fatal(result.Diagnostics)
	}
	if result.Value.Inspect() != "(Ok(Some(3)), Ok(()), Ok(Some(next)))" {
		t.Fatal(result.Value)
	}

}

func TestVMStreamUse(t *testing.T) {
	program, reports := compiler.Compile(engine.AnalyzeTypes("scope.mk", `let n=21;(input_stream().use(fn(s){let line=s.next()?;ok(n*line.unwrapOr("").len())}),input())`))
	if len(reports) != 0 {
		t.Fatal(reports)
	}
	lines := programio.NewLines(strings.NewReader("ab\ntail"))
	result := RunWithOptions(program, Options{Stdin: lines})
	if len(result.Diagnostics) != 0 || lines.Busy() {
		t.Fatal(result.Diagnostics)
	}
	if result.Value.Inspect() != "(Ok(42), Ok(Some(tail)))" {
		t.Fatal(result.Value)
	}
}
