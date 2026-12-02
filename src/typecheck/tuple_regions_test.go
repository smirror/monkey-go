package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
	"testing"
)

func TestTupleRegionNeverFieldIsEmpty(t *testing.T) {
	typ := construct(types.Tuple, types.I64, types.NeverType)
	if got := tupleMatchRegions(typ); len(got) != 0 {
		t.Fatal("tuple with impossible element has inhabitants")
	}
}

func TestTupleRegionPartitionRetainsOtherPositions(t *testing.T) {
	typ := construct(types.Tuple, types.Bool, types.Bool)
	regions := tupleMatchRegions(typ)
	pattern := &ast.Pattern{Kind: ast.TuplePattern, Elements: []*ast.Pattern{
		{Kind: ast.LiteralPattern, Literal: &ast.Boolean{Value: true}},
		{Kind: ast.LiteralPattern, Literal: &ast.Boolean{Value: true}},
	}}
	yes, no := splitTupleRegion(regions[0], pattern)
	if len(yes) != 1 {
		t.Fatal("incorrect intersection")
	}
	if len(no) != 2 {
		t.Fatal("complement must distinguish first failing position")
	}
	again, _ := splitMatchRegions(no, pattern)
	if len(again) != 0 {
		t.Fatal("matched values remained in complement")
	}
	if len(regions[0].fields[0]) != 2 {
		t.Fatal("partition mutated input")
	}
}
