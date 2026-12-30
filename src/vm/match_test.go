package vm

import (
	"monkey-go/src/bytecode"
	"monkey-go/src/object"
	"monkey-go/src/types"
	"testing"
)

func TestMatchBindingsCommitOnlyOnSuccess(t *testing.T) {
	plan := bytecode.MatchPlan{Steps: bytecode.PatternPlan{
		{Kind: bytecode.PatternTuple, Arg: 2},
		{Kind: bytecode.PatternBind},
		{Kind: bytecode.PatternLiteral},
	}, Literals: 1}
	old := &bindingCell{value: &object.Integer{Value: 1}}
	m := machine{program: &bytecode.Program{Matches: []bytecode.MatchPlan{plan}}, globals: []object.Object{old}}
	for _, test := range []struct {
		expected bool
		literal  int64
	}{{false, 1}, {true, 2}} {
		m.stack = []object.Object{&object.Tuple{Elements: []object.Object{&object.Integer{Value: 42}, &object.Integer{Value: 2}}}, &object.Integer{Value: test.literal}}
		if err := m.matchPattern(0); err != nil {
			t.Fatal(err)
		}
		if m.stack[0].(*object.Boolean).Value != test.expected {
			t.Fatal("incorrect match")
		}
		if !test.expected && m.globals[0] != old {
			t.Fatal("failed arm changed binding")
		}
	}
	if m.globals[0].Inspect() != "42" || old.value.Inspect() != "1" {
		t.Fatal("binding cell was not replaced")
	}
}

func TestMatchEnumNominalIdentity(t *testing.T) {
	variants := []types.Variant{{Name: "A"}}
	layout, _ := types.NewEnum("E", variants)
	other, _ := types.NewEnum("E", variants)
	value, _ := object.NewEnum(other, "A", nil)
	s := matchExecution{}
	if s.enum(value, bytecode.EnumPlan{Layout: layout, Variant: "A"}) {
		t.Fatal("wrong nominal type matched")
	}
	if !s.enum(value, bytecode.EnumPlan{Layout: other, Variant: "A"}) {
		t.Fatal("matching variant rejected")
	}
}

func TestMatchOperationFailures(t *testing.T) {
	m := machine{program: &bytecode.Program{Matches: []bytecode.MatchPlan{{Steps: bytecode.PatternPlan{{Kind: bytecode.PatternIgnore}}}}}}
	if m.matchPattern(0) == nil {
		t.Fatal("underflow accepted")
	}
	if m.matchOperation(bytecode.Instruction{Op: bytecode.MatchFail}) == nil {
		t.Fatal("non-exhaustive accepted")
	}
}
