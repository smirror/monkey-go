package bytecode

import (
	"monkey-go/src/types"
	"testing"
)

func dynamicDescriptorFixture(t *testing.T) (*types.Type, *types.Interface) {
	t.Helper()
	layout, err := types.NewStruct("P", []types.Field{{Name: "x", Type: types.I64}})
	if err != nil {
		t.Fatal(err)
	}
	sig, err := types.Callable(nil, types.I64)
	if err != nil {
		t.Fatal(err)
	}
	contract, err := types.NewInterface("Reader", []types.Requirement{{Name: "read", Signature: sig}})
	if err != nil {
		t.Fatal(err)
	}
	return layout, contract
}

func TestDynamicIntrinsicPlan(t *testing.T) {
	sig, _ := types.Callable(nil, types.I64)
	sized, _ := types.NewInterface("Sized", []types.Requirement{{Name: "len", Signature: sig}})
	plan := DynamicPackPlan{Layout: types.Text, Contract: sized}
	if !plan.Valid() || len(plan.WitnessMethods()) != 0 {
		t.Fatal("expected an intrinsic operation")
	}
	plan.Layout = types.IntRange
	if plan.Valid() {
		t.Fatal("invalid range.len pack accepted")
	}
	plan.Layout, plan.Contract = dynamicDescriptorFixture(t)
	if len(plan.WitnessMethods()) != 1 {
		t.Fatal("missing nominal closure")
	}
}

func TestDynamicDescriptorValidation(t *testing.T) {
	layout, contract := dynamicDescriptorFixture(t)
	p := Program{DynamicPacks: []DynamicPackPlan{{Layout: layout, Contract: contract}}, DynamicCalls: []DynamicCallPlan{{Contract: contract, Name: "read"}}}
	if err := p.validateDynamicTables(); err != nil {
		t.Fatal(err)
	}
	for _, op := range []Opcode{DynamicPack, DynamicResolve} {
		if err := p.validateDynamicInstruction(Instruction{Op: op}); err != nil {
			t.Fatal(err)
		}
		if err := p.validateDynamicInstruction(Instruction{Op: op, Arg: 1}); err == nil {
			t.Fatal("out of bounds dynamic operand accepted")
		}
	}
}

func TestDynamicDescriptorRejections(t *testing.T) {
	layout, contract := dynamicDescriptorFixture(t)
	for _, plan := range []DynamicPackPlan{{}, {Layout: layout}, {Layout: types.I64, Contract: contract}} {
		p := Program{DynamicPacks: []DynamicPackPlan{plan}}
		if p.validateDynamicTables() == nil {
			t.Fatal("invalid pack accepted")
		}
	}
	for _, plan := range []DynamicCallPlan{{}, {Contract: contract, Name: "missing"}} {
		p := Program{DynamicCalls: []DynamicCallPlan{plan}}
		if p.validateDynamicTables() == nil {
			t.Fatal("invalid call accepted")
		}
	}
	p := Program{DynamicPacks: make([]DynamicPackPlan, MaxSlots+1)}
	if p.validateDynamicTables() == nil {
		t.Fatal("oversized pack table accepted")
	}
}
