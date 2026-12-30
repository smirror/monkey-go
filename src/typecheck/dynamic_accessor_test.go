package typecheck_test

import (
	"monkey-go/src/ast"
	"monkey-go/src/engine"
	"monkey-go/src/types"
	"testing"
)

func TestCheckedDynamicCoercionAccessor(t *testing.T) {
	result := engine.AnalyzeTypes("dynamic.mk", `interface R{read(self)->i64};struct P{x:i64};impl P:R{read(self){self.x}};let r:dyn R=P{x:42};r.read()`)
	if len(result.Diagnostics) != 0 {
		t.Fatal(result.Diagnostics)
	}
	nodes := result.Analysis.Program.Statements
	value := nodes[len(nodes)-2].(*ast.LetStatement).Value
	source, target := result.DynamicCoercion(value)
	if source.Kind() != types.Struct || target.Kind() != types.Dynamic {
		t.Fatal(source, target)
	}
	_, target = result.DynamicCoercion(nodes[len(nodes)-1].(*ast.ExpressionStatement).Expression)
	if target != nil {
		t.Fatal("unexpected coercion")
	}
}
