package bytecode

import (
	"monkey-go/src/token"
	"testing"
)

func TestPatternPlanValidation(t *testing.T) {
	valid := PatternPlan{{PatternTuple, 2}, {PatternBind, 0}, {PatternUnit, 0}}
	if err := valid.validate(1, nil); err != nil {
		t.Fatal(err)
	}
	for _, plan := range []PatternPlan{
		nil,
		{{PatternTuple, 0}},
		{{PatternTuple, MaxStack + 1}},
		{{PatternTuple, 2}, {PatternBind, 0}},
		{{PatternIgnore, 0}, {PatternIgnore, 0}},
		{{PatternTuple, 2}, {PatternBind, 0}, {PatternBind, 0}},
		{{PatternBind, 1}},
		{{PatternUnit, 1}},
		{{PatternIgnore, 1}},
		{{0, 0}},
		make(PatternPlan, MaxStack+1),
	} {
		if err := plan.validate(1, nil); err == nil {
			t.Fatal("invalid plan accepted", plan)
		}
	}
}

func TestPatternOperandValidation(t *testing.T) {
	code, err := Encode([]Instruction{{Destructure, 0}, {Halt, 0}})
	if err != nil {
		t.Fatal(err)
	}
	p := &Program{Version: Version, Code: code, Spans: make([]token.Span, 2), Slots: 1}
	if err := p.Validate(); err == nil {
		t.Fatal("missing pattern accepted")
	}
	p.Patterns = []PatternPlan{{{PatternBind, 1}}}
	if err := p.Validate(); err == nil {
		t.Fatal("invalid slot accepted")
	}
	p.Patterns = []PatternPlan{{{PatternBind, 0}}}
	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}
	p.Patterns = make([]PatternPlan, MaxSlots+1)
	if err := p.Validate(); err == nil {
		t.Fatal("oversized pattern table accepted")
	}
}
