package compiler

import (
	"monkey-go/src/ast"
	"monkey-go/src/bytecode"
	"testing"
)

func TestCheckedDynamicLowering(t *testing.T) {
	for _, source := range []string{
		`interface Size{len(self)->i64};impl String:Size{};let s:dyn Size="雪";s.len()`,
		`interface R{read(self)->i64};struct P{x:i64};impl P:R{read(self){self.x}};let r:dyn R=P{x:42};r.read()`,
		`interface R{read(self)->i64};struct P<T>{x:T};impl P<i64>:R{read(self){self.x}};fn make<T:R>(x:T)->dyn R{x};make(P<i64>{x:42}).read()`,
		`interface R{read(self)->i64};struct P{x:i64};impl P:R{read(self){self.x}};let r:dyn R=P{x:42};let a:Array<dyn R>=[r];a.map(fn(v){v.read()})`,
	} {
		t.Run(source, func(t *testing.T) {
			c := testCompiler(t, source)
			c.witnesses = c.checked.Analysis.ConstraintWitnesses
			c.statements(c.checked.Analysis.Program.Statements)
			c.compileQueued()
			if c.failure != nil {
				t.Fatal(c.failure)
			}
			assertDynamicOps(t, c.instructions)
		})
	}
}

func assertDynamicOps(t *testing.T, code []bytecode.Instruction) {
	t.Helper()
	var packed, resolved bool
	for _, inst := range code {
		if inst.Op == bytecode.DynamicPack {
			packed = true
		}
		if inst.Op == bytecode.DynamicResolve {
			resolved = true
		}
	}
	if !packed || !resolved {
		t.Fatal("missing dynamic operations")
	}
}

func TestDynamicPackTableLimit(t *testing.T) {
	c := testCompiler(t, `interface R{read(self)->i64};struct P{x:i64};impl P:R{read(self){self.x}};let r:dyn R=P{x:42}`)
	c.witnesses = c.checked.Analysis.ConstraintWitnesses
	nodes := c.checked.Analysis.Program.Statements
	c.statements(nodes[:len(nodes)-1])
	c.program.DynamicPacks = make([]bytecode.DynamicPackPlan, bytecode.MaxSlots)
	c.statement(nodes[len(nodes)-1])
	assertLoweringFailure(t, c, "dynamic pack table limit")
}

func TestDynamicCallTableLimit(t *testing.T) {
	c := testCompiler(t, `interface R{read(self)->i64};struct P{x:i64};impl P:R{read(self){self.x}};let r:dyn R=P{x:42};r.read()`)
	c.witnesses = c.checked.Analysis.ConstraintWitnesses
	nodes := c.checked.Analysis.Program.Statements
	c.statements(nodes[:len(nodes)-1])
	c.program.DynamicCalls = make([]bytecode.DynamicCallPlan, bytecode.MaxSlots)
	node := nodes[len(nodes)-1].(*ast.ExpressionStatement).Expression
	c.expression(node)
	assertLoweringFailure(t, c, "dynamic call table limit")
}
