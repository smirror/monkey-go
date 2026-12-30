package compiler

import (
	"monkey-go/src/ast"
	"monkey-go/src/bytecode"
	"testing"
)

func TestMatchLoweringPlans(t *testing.T) {
	for _, source := range []string{
		`while let (true,Some(x))=(true,some(42)){break}`,
		`if let Some(x)=some(1){x}`,
		`enum E{A,B(i64)};match E.B(42){E.A=>0,E.B(x)=>x}`,
		`let v:Option<i64>=Option.Some(42);match v{None=>0,Some(x)=>x}`,
		`let v:Result<i64,String>=Result.Err("no");match v{Ok(x)=>x,Err(_)=>42}`,
		`struct P{x:i64};let p=P{x:42};match p{P{x:0}=>0,P{x}=>x}`,
		`match (true,42){(false,_)=>0,(true,x) if x>0=>x,_=>0}`,
	} {
		t.Run(source, func(t *testing.T) {
			c := testCompiler(t, source)
			c.statements(c.checked.Analysis.Program.Statements)
			if c.failure != nil {
				t.Fatal(c.failure)
			}
			if len(c.program.Matches) == 0 {
				t.Fatal("no match plans")
			}
		})
	}
}

func TestMatchLoweringLimits(t *testing.T) {
	c := testCompiler(t, `match 42{_=>42}`)
	node := c.checked.Analysis.Program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.MatchExpression)
	c.program.Slots = bytecode.MaxSlots
	c.matchExpression(node)
	assertLoweringFailure(t, c, "subject slot limit")
	c = testCompiler(t, `match 42{_=>42}`)
	node = c.checked.Analysis.Program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.MatchExpression)
	c.program.Matches = make([]bytecode.MatchPlan, bytecode.MaxSlots)
	c.matchExpression(node)
	assertLoweringFailure(t, c, "match plan limit")
}
