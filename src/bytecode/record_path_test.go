package bytecode

import (
	"monkey-go/src/token"
	"monkey-go/src/types"
	"testing"
)

func TestRecordPathValidation(t *testing.T) {
	layout, err := types.NewStruct("P", []types.Field{{Name: "x", Type: types.I64}})
	if err != nil {
		t.Fatal(err)
	}
	p := Program{Records: []RecordPlan{{Layout: layout, Fields: []string{"x"}}}}
	for _, tc := range []struct {
		path  RecordPath
		valid bool
	}{
		{RecordPath{Slot: 0, Steps: []uint32{0}}, true},
		{RecordPath{Slot: 1, Steps: []uint32{0}}, false},
		{RecordPath{Slot: 0}, false},
		{RecordPath{Steps: []uint32{1}}, false},
		{RecordPath{Steps: []uint32{0, 0}}, false},
	} {
		p.RecordPaths = []RecordPath{tc.path}
		if (p.validateRecordPath(0, 1) == nil) != tc.valid {
			t.Fatal(tc)
		}
	}
	if p.validateRecordPath(1, 1) == nil {
		t.Fatal("missing path accepted")
	}
}

func TestRecordPathProgramValidation(t *testing.T) {
	layout, err := types.NewStruct("P", []types.Field{{Name: "x", Type: types.I64}})
	if err != nil {
		t.Fatal(err)
	}
	code, err := Encode([]Instruction{{Op: RecordCapture}, {Op: RecordCommit}, {Op: Halt}})
	if err != nil {
		t.Fatal(err)
	}
	p := Program{Version: Version, Code: code, Spans: make([]token.Span, 3), Slots: 1, Records: []RecordPlan{{Layout: layout, Fields: []string{"x"}}}}
	if p.Validate() == nil {
		t.Fatal("missing path accepted")
	}
	p.RecordPaths = []RecordPath{{Slot: 0, Steps: []uint32{0}}}
	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}
	p.RecordPaths = make([]RecordPath, MaxSlots+1)
	if p.Validate() == nil {
		t.Fatal("oversized path table accepted")
	}
}
