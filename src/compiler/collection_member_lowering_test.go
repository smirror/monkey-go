package compiler

import (
	"monkey-go/src/ast"
	"monkey-go/src/bytecode"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
	"testing"
)

func TestCollectionMemberLowering(t *testing.T) {
	for _, source := range []string{
		`[1,2].iter().map(fn(x){x+1}).filter(fn(x){x>2}).take(1).collect()`,
		`Iterator.unfold(1,fn(n){some((n,n+1))})`,
		`"雪".iter()`,
		`{2:20,1:22}.entries()`,
		`{2:20,1:22}.keys()`,
		`{2:20,1:22}.values()`,
		`(42,true).len()`,
		`[42].get(0)`,
		`let x = if true {some(42)} else {none()}; x.isSome()`,
		`let mut total=0;for (k,v) in {1:42}.entries(){total+=v};total`,
	} {
		t.Run(source, func(t *testing.T) {
			c := testCompiler(t, source)
			c.statements(c.checked.Analysis.Program.Statements)
			if c.failure != nil {
				t.Fatal(c.failure)
			}
			assertCollectionInstruction(t, c.instructions)
		})
	}
}

func assertCollectionInstruction(t *testing.T, instructions []bytecode.Instruction) {
	t.Helper()
	for _, inst := range instructions {
		if inst.Op == bytecode.CollectionMember {
			return
		}
	}
	t.Fatal("missing collection operation")
}

func TestCollectionMemberEligibility(t *testing.T) {
	for _, tc := range []struct {
		source string
		kind   semantic.CallKind
	}{
		{`struct P{x:i64};method P.len(self){self.x};P{x:1}.len()`, semantic.MethodCall},
		{`struct Q{len:fn()->i64};Q{len:fn(){1}}.len()`, semantic.FieldCall},
		{`enum E{len(i64)};E.len(1)`, semantic.TypeMemberCall},
	} {
		c := testCompiler(t, tc.source)
		stmts := c.checked.Analysis.Program.Statements
		n := stmts[len(stmts)-1].(*ast.ExpressionStatement).Expression.(*ast.CallExpression)
		call := c.checked.Analysis.Calls[n]
		if call.Kind != tc.kind || c.collectionMember(n, call) {
			t.Fatal("incorrect member dispatch", tc.source, call)
		}
	}
}

func TestCollectionMemberReceiverMismatch(t *testing.T) {
	if collectionReceiver("iter", types.Bool) {
		t.Fatal("invalid receiver")
	}
	if collectionReceiver("missing", types.Text) {
		t.Fatal("unknown member")
	}
	c := testCompiler(t, `[1].len()`)
	call := c.checked.Analysis.Program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.CallExpression)
	call.Arguments = []ast.Expression{&ast.IntegerLiteral{Value: 1}}
	if !c.collectionMember(call, c.checked.Analysis.Calls[call]) {
		t.Fatal("missing intrinsic")
	}
	assertLoweringFailure(t, c, "arity")
}
func TestUnionMemberRequiresAllAlternatives(t *testing.T) {
	mixed, _ := types.Join(types.NoneType, types.I64)
	if collectionReceiver("isSome", mixed) {
		t.Fatal("integer admitted as an Option")
	}
}
