package compiler

import (
	"monkey-go/src/ast"
	"monkey-go/src/bytecode"
	"monkey-go/src/engine"
	"monkey-go/src/semantic"
	"strings"
	"testing"
)

func testCompiler(t *testing.T, source string) *compiler {
	t.Helper()
	checked := engine.AnalyzeTypes("vm.mk", source)
	if !acceptedAnalysis(checked) {
		t.Fatal(checked.Diagnostics)
	}
	return &compiler{
		checked: checked,
		slots: make(map[semantic.BindingID]uint32),
		program: bytecode.Program{Version: bytecode.Version},
	}
}

func assertLoweringFailure(t *testing.T, c *compiler, want string) {
	t.Helper()
	if c.failure == nil {
		t.Fatal("lowering accepted unsupported input")
	}
	if !strings.Contains(c.failure.Message, want) {
		t.Fatalf("got %q, want %q", c.failure.Message, want)
	}
}

func TestRootSlotLimit(t *testing.T) {
	c := testCompiler(t, "let x = 1")
	c.program.Slots = bytecode.MaxSlots
	c.statement(c.checked.Analysis.Program.Statements[0])
	assertLoweringFailure(t, c, "slot limit")
}

func TestDeclarationWithoutBinding(t *testing.T) {
	c := testCompiler(t, "1")
	c.statement(&ast.LetStatement{Name: &ast.Identifier{Value: "x"}, Value: &ast.IntegerLiteral{Value: 1}})
	assertLoweringFailure(t, c, "root bindings")
}

func TestUnsupportedAssignmentTarget(t *testing.T) {
	c := testCompiler(t, "1")
	c.assignment(&ast.InfixExpression{Operator: "=", Left: &ast.IntegerLiteral{Value: 1}})
	assertLoweringFailure(t, c, "assignment target")
}

func TestAssignmentToUnavailableSlot(t *testing.T) {
	c := testCompiler(t, "let mut x = 1; x = 2")
	stmt := c.checked.Analysis.Program.Statements[1].(*ast.ExpressionStatement)
	c.assignment(stmt.Expression.(*ast.InfixExpression))
	assertLoweringFailure(t, c, "not available")
}

func TestUnsupportedPrefix(t *testing.T) {
	c := testCompiler(t, "1")
	c.prefix(&ast.PrefixExpression{Operator: "?", Right: &ast.IntegerLiteral{Value: 1}})
	assertLoweringFailure(t, c, "prefix operator")
}

func TestMissingCheckedOperator(t *testing.T) {
	c := testCompiler(t, "1")
	c.binary(&ast.InfixExpression{Operator: "+", Left: &ast.IntegerLiteral{Value: 1}, Right: &ast.IntegerLiteral{Value: 2}})
	assertLoweringFailure(t, c, "missing checked operator")
}

func TestCompileStopsAfterFailure(t *testing.T) {
	c := testCompiler(t, "fn<T>(x:T)->T{x}; 1")
	c.checked.Analysis.Frames=nil
	c.statements(c.checked.Analysis.Program.Statements)
	assertLoweringFailure(t, c, "invalid compiled generic template")
	if len(c.instructions) != 0 {
		t.Fatal("lowered statements after compile failure")
	}
}

func TestBlockStatement(t *testing.T) {
	c := testCompiler(t, "42")
	c.statement(&ast.BlockStatement{Statements: c.checked.Analysis.Program.Statements})
	if len(c.instructions) != 1 {
		t.Fatal("block did not lower its value")
	}
	if c.instructions[0].Op != bytecode.Constant {
		t.Fatal("unexpected block instruction")
	}
}

func TestFinishRejectsInvalidBytecode(t *testing.T) {
	c := testCompiler(t, "1")
	c.instructions = []bytecode.Instruction{{Op: bytecode.Constant, Arg: 7}, {Op: bytecode.Halt}}
	p, diagnostics := c.finish()
	if p != nil {
		t.Fatal("returned invalid bytecode")
	}
	if len(diagnostics) != 1 {
		t.Fatal(diagnostics)
	}
}

func TestMatrixLiteralShape(t *testing.T) {
	c := testCompiler(t, "[1,2;3,4]")
	c.statements(c.checked.Analysis.Program.Statements)
	want := bytecode.Instruction{Op: bytecode.Matrix, Arg: bytecode.MatrixOperand(2, 2)}
	if got := c.instructions[len(c.instructions)-1]; got != want {
		t.Fatal(got)
	}
	c.matrixLiteral(&ast.MatrixLiteral{Rows: 1, Columns: 2})
	assertLoweringFailure(t, c, "invalid or oversized matrix literal")
}

func TestIndexedAssignmentLowering(t *testing.T) {
	c := testCompiler(t, "let mut a=[1]; a[0]=2")
	c.statements(c.checked.Analysis.Program.Statements)
	if c.failure!=nil{t.Fatal(c.failure)}
	if c.instructions[len(c.instructions)-1].Op!=bytecode.UpdateCommit{t.Fatal("missing path commit")}
}

func TestIndexedMatrixSliceGuardsAllBounds(t *testing.T) {
	c := testCompiler(t, `let a=[[1;2]];a[0][0:2,0:1]`)
	c.statements(c.checked.Analysis.Program.Statements)
	if c.failure!=nil { t.Fatal(c.failure) }
	last := c.instructions[len(c.instructions)-1]
	member,ok := bytecode.CollectionMemberSpec(last.Arg)
	if !ok || member.Name!="matrixSlice" { t.Fatal(last) }
	for _,inst := range c.instructions {
		if inst.Op==bytecode.SliceGuard && int(inst.Arg)==len(c.instructions) { return }
	}
	t.Fatal("missing forward slice guard")
}

func TestValueSliceUsesClippedBounds(t *testing.T) {
	c := testCompiler(t, "[1,2][:1]")
	c.statements(c.checked.Analysis.Program.Statements)
	if c.failure!=nil{t.Fatal(c.failure)}
	last:=c.instructions[len(c.instructions)-1]
	member,ok:=bytecode.CollectionMemberSpec(last.Arg)
	if last.Op!=bytecode.CollectionMember || !ok || member.Name!="slice" || member.Arity!=3 {t.Fatal(last)}
}

func TestInvalidStructPatternLayout(t *testing.T) {
	c := testCompiler(t, "42")
	pattern := &ast.Pattern{Kind: ast.StructPattern, StructType: &ast.TypeExpression{}}
	c.destructurePattern(pattern)
	assertLoweringFailure(t, c, "compiled record requires a concrete nominal struct")
}

func TestRecordAssignmentPathLimit(t *testing.T) {
	c:=testCompiler(t,"struct P{x:i64}; let mut p=P{x:1}; p.x=2")
	c.statements(c.checked.Analysis.Program.Statements[:2])
	c.program.RecordPaths=make([]bytecode.RecordPath,bytecode.MaxSlots)
	c.statement(c.checked.Analysis.Program.Statements[2])
	assertLoweringFailure(t,c,"record path limit")
}

func TestRecordAssignmentMissingOperator(t *testing.T){
	c:=testCompiler(t,"struct P{x:i64}; let mut p=P{x:1}; p.x+=2")
	c.statements(c.checked.Analysis.Program.Statements[:2])
	node:=c.checked.Analysis.Program.Statements[2].(*ast.ExpressionStatement).Expression.(*ast.InfixExpression)
	delete(c.checked.Operations,node)
	c.assignment(node)
	assertLoweringFailure(t,c,"missing checked compound operator")
}
