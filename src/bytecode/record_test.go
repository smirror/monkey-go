package bytecode

import (
	"monkey-go/src/token"
	"monkey-go/src/types"
	"testing"
)

func TestRecordPlanValidation(t *testing.T) {
	layout, err := types.NewStruct("P", []types.Field{{Name: "x", Type: types.I64}, {Name: "y", Type: types.I64}})
	if err != nil {
		t.Fatal(err)
	}
	for _, plan := range []RecordPlan{
		{},
		{Layout: types.I64},
		{Layout: layout, Fields: []string{"missing"}},
		{Layout: layout, Fields: []string{"x", "x"}},
		{Layout: layout, Fields: make([]string, MaxStack+1)},
	} {
		if err := plan.validate(); err == nil {
			t.Fatal("invalid record plan accepted", plan)
		}
	}
	if err := (RecordPlan{Layout: layout, Fields: []string{"y", "x"}}).validate(); err != nil {
		t.Fatal(err)
	}
}

func TestRecordOperandValidation(t *testing.T) {
	layout, err := types.NewStruct("P", []types.Field{{Name: "x", Type: types.I64}, {Name: "y", Type: types.I64}})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		op     Opcode
		fields []string
		valid  bool
	}{
		{RecordNew, []string{"x"}, false},
		{RecordNew, []string{"y", "x"}, true},
		{RecordField, []string{"x", "y"}, false},
		{RecordField, nil, false},
		{RecordField, []string{"x"}, true},
	} {
		code, err := Encode([]Instruction{{tc.op, 0}, {Halt, 0}})
		if err != nil {
			t.Fatal(err)
		}
		p := Program{Version: Version, Code: code, Spans: make([]token.Span, 2), Records: []RecordPlan{{Layout: layout, Fields: tc.fields}}}
		if (p.Validate() == nil) != tc.valid {
			t.Fatal("wrong record validation", tc)
		}
	}
}

func TestRecordPatternValidation(t *testing.T) {
	layout, err := types.NewStruct("P", []types.Field{{Name: "x", Type: types.I64}})
	if err != nil {
		t.Fatal(err)
	}
	records := []RecordPlan{{Layout: layout, Fields: []string{"x"}}}
	plan := PatternPlan{{PatternRecord, 0}, {PatternBind, 0}}
	if err := plan.validate(1, records); err != nil {
		t.Fatal(err)
	}
	if err := plan.validate(1, nil); err == nil {
		t.Fatal("missing record descriptor accepted")
	}
	if err := plan[:1].validate(1, records); err == nil {
		t.Fatal("incomplete record pattern accepted")
	}
}
