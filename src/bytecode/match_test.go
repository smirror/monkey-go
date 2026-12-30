package bytecode

import (
	"monkey-go/src/types"
	"testing"
)

func TestMatchPlanValidation(t *testing.T) {
	layout, err := types.NewEnum("E", []types.Variant{{Name: "A", Payload: []*types.Type{types.I64}}})
	if err != nil {
		t.Fatal(err)
	}
	p := Program{Enums: []EnumPlan{{Layout: layout, Variant: "A"}}}
	if err := p.validateMatchTables(); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		plan  MatchPlan
		valid bool
	}{
		{MatchPlan{Steps: PatternPlan{{PatternEnum, 0}, {PatternBind, 0}}}, true},
		{MatchPlan{Steps: PatternPlan{{PatternEnum, 1}, {PatternBind, 0}}}, false},
		{MatchPlan{Steps: PatternPlan{{PatternEnum, 0}}}, false},
		{MatchPlan{Steps: PatternPlan{{PatternSome, 0}, {PatternLiteral, 0}}, Literals: 1}, true},
		{MatchPlan{Steps: PatternPlan{{PatternSome, 0}, {PatternLiteral, 1}}, Literals: 1}, false},
		{MatchPlan{Steps: PatternPlan{{PatternNone, 1}}}, false},
		{MatchPlan{Steps: PatternPlan{{PatternBind, 1}}}, false},
	} {
		p.Matches = []MatchPlan{tc.plan}
		if (p.validateMatchOperand(0, 1) == nil) != tc.valid {
			t.Fatal(tc)
		}
	}
	if p.validateMatchOperand(1, 1) == nil {
		t.Fatal("invalid match index accepted")
	}
}

func TestEnumPlanRejectsInvalid(t *testing.T) {
	for _, plan := range []EnumPlan{{}, {Layout: types.I64}, {Layout: types.Bool, Variant: "A"}} {
		if _, err := plan.Arity(); err == nil {
			t.Fatal(plan)
		}
	}
}
