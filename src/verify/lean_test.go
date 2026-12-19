package verify

import (
	"context"
	"fmt"
	"monkey-go/src/ast"
	"monkey-go/src/bytecode"
	"monkey-go/src/conformance"
	"monkey-go/src/engine"
	"monkey-go/src/types"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var scalarOp = map[string]string{"+": "add", "*": "mul", "<": "lt", "==": "eq"}

// A closed grammar also ensures that unsafe source evaluation in the
// translation query can only mean integer overflow.
func modelExpression(node ast.Node) (string, error) {
	switch n := node.(type) {
	case *ast.Identifier:
		if n.Value == "x" {
			return ".input", nil
		}
	case *ast.IntegerLiteral:
		return fmt.Sprintf("(.lit (.int %d))", n.Value), nil
	case *ast.Boolean:
		return fmt.Sprintf("(.lit (.flag %t))", n.Value), nil
	case *ast.BlockStatement:
		if n != nil && len(n.Statements) == 1 {
			return modelExpression(n.Statements[0])
		}
	case *ast.ExpressionStatement:
		return modelExpression(n.Expression)
	case *ast.InfixExpression:
		if op := scalarOp[n.Operator]; op != "" {
			return modelChildren(".bin ."+op, n.Left, n.Right)
		}
	case *ast.IfExpression:
		return modelChildren(".branch", n.Condition, n.Consequence, n.Alternative)
	}
	return "", fmt.Errorf("unsupported scalar syntax %T", node)
}

func modelChildren(head string, children ...ast.Node) (string, error) {
	for _, child := range children {
		part, err := modelExpression(child)
		if err != nil {
			return "", err
		}
		head += " " + part
	}
	return "(" + head + ")", nil
}

func modelInstruction(inst bytecode.Instruction, p *bytecode.Program, pc uint32) (string, error) {
	switch inst.Op {
	case bytecode.Load:
		if inst.Arg == 0 {
			return ".load", nil
		}
	case bytecode.Constant:
		c := p.Constants[inst.Arg]
		if c.Kind == types.Integer && c.Descriptor == nil {
			return fmt.Sprintf(".push (.int %d)", c.Integer), nil
		}
		if c.Kind == types.Boolean {
			return fmt.Sprintf(".push (.flag %t)", c.Bool), nil
		}
	case bytecode.Binary:
		symbol, _ := bytecode.BinarySymbol(inst.Arg)
		if op := scalarOp[symbol]; op != "" {
			return ".binary ." + op, nil
		}
	case bytecode.Jump, bytecode.JumpFalse:
		if inst.Arg <= pc || inst.Arg >= p.Functions[0].End {
			return "", fmt.Errorf("invalid forward jump at pc %d", pc)
		}
		name := ".jump"
		if inst.Op == bytecode.JumpFalse {
			name = ".jumpFalse"
		}
		return fmt.Sprintf("%s %d", name, inst.Arg-pc-1), nil
	}
	return "", fmt.Errorf("unsupported instruction at pc %d: %+v", pc, inst)
}

func modelCode(t *testing.T, p *bytecode.Program) string {
	t.Helper()
	if len(p.Functions) != 1 || p.Functions[0].Arity != 1 {
		t.Fatal("expected a unary function")
	}
	f := p.Functions[0]
	var code []string
	for pc := f.Entry; pc < f.End; pc++ {
		inst, err := bytecode.Decode(p.Code, int(pc))
		if err != nil {
			t.Fatal(err)
		}
		if pc+1 == f.End {
			if inst.Op != bytecode.Return {
				t.Fatal("missing terminal Return")
			}
			break
		}
		op, err := modelInstruction(inst, p, pc)
		if err != nil {
			t.Fatal(err)
		}
		code = append(code, op)
	}
	return "[" + strings.Join(code, ", ") + "]"
}

func modelCase(t *testing.T, example conformance.ScalarCase) string {
	t.Helper()
	checked := engine.AnalyzeTypes("case.mk", example.Source(0))
	if !acceptedUnit(checked) {
		t.Fatal(checked.Diagnostics)
	}
	declaration := checked.Analysis.Program.Statements[0].(*ast.LetStatement)
	expr, err := modelExpression(declaration.Value.(*ast.FunctionLiteral).Body)
	if err != nil {
		t.Fatal(err)
	}
	var samples []string
	var code string
	for _, x := range conformance.ScalarInputs() {
		p, got := scalarProgram(t, example.Source(x))
		actual := modelCode(t, p)
		if code != "" && actual != code {
			t.Fatal("input changed the compiled body")
		}
		code = actual
		value := "none"
		if n, ok := strings.CutPrefix(got.result, "i64:"); ok {
			value = "some (" + n + ")"
		}
		samples = append(samples, fmt.Sprintf("(%d, %s)", x, value))
	}
	return fmt.Sprintf(`
namespace Sample_%s
def tree : Monkey.Expr := %s
def emitted : Monkey.Code := %s
example : Monkey.compile tree = emitted := by decide
#guard Monkey.agrees tree emitted [%s]
end Sample_%[1]s
`, example.Name, expr, code, strings.Join(samples, ", "))
}

func TestLeanScalarModel(t *testing.T) {
	if os.Getenv("MONKEY_TEST_LEAN") != "1" {
		t.Skip("requires the pinned lean-toolchain")
	}
	const dir = "testdata/lean"
	source, err := os.ReadFile(filepath.Join(dir, "Scalar.lean"))
	if err != nil {
		t.Fatal(err)
	}
	var file strings.Builder
	file.Write(source)
	for _, example := range conformance.ScalarCases() {
		file.WriteString(modelCase(t, example))
	}
	path := artifact(t, "Cases.lean", file.String())
	ctx, cancel := context.WithTimeout(t.Context(), 60*time.Second)
	defer cancel()
	lean := func(args ...string) string {
		cmd := exec.CommandContext(ctx, "lean", args...)
		cmd.Dir = dir
		return testCommand(t, cmd)
	}
	pin, err := os.ReadFile(filepath.Join(dir, "lean-toolchain"))
	if err != nil {
		t.Fatal(err)
	}
	version := lean("--version")
	artifact(t, "version.txt", version)
	want := strings.TrimPrefix(strings.TrimSpace(string(pin)), "leanprover/lean4:v")
	if !strings.HasPrefix(version, "Lean (version "+want+",") {
		t.Fatalf("expected Lean %s, got %s", want, version)
	}
	out := lean("-DwarningAsError=true", path)
	artifact(t, "proof.log", out)
	const axioms = `'Monkey.checked_exact' depends on axioms: [propext, Quot.sound]
'Monkey.compile_correct' depends on axioms: [propext, Classical.choice, Quot.sound]`
	if strings.TrimSpace(out) != axioms {
		t.Fatalf("unexpected axiom report: %s", out)
	}
	t.Log(out)
}

func TestLeanRejectsUnsupportedInstruction(t *testing.T) {
	p := &bytecode.Program{Functions: []bytecode.Function{{End: 4}}}
	for _, inst := range []bytecode.Instruction{
		{Op: bytecode.Jump, Arg: 1}, {Op: bytecode.JumpFalse, Arg: 4},
		{Op: bytecode.Load, Arg: 1}, {Op: bytecode.Return},
	} {
		if _, err := modelInstruction(inst, p, 1); err == nil {
			t.Fatalf("accepted %+v", inst)
		}
	}
}
