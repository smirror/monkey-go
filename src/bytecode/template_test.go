package bytecode

import (
	"monkey-go/src/types"
	"testing"
)

func templateFixture(t *testing.T) *Program {
	t.Helper()
	x, u := types.FreshVariable(), types.FreshVariable()
	family, _ := types.NewGenericStruct("Box", []*types.Type{x}, []types.Field{{Name: "x", Type: x}})
	owner, _ := family.Apply(types.I64)
	body, _ := types.Callable([]types.Parameter{{Type: u}}, u)
	poly, _ := types.QuantifyMember([]*types.Type{x, u}, body, 1)
	remaining, _ := types.Quantify([]*types.Type{u}, body)
	fn, _ := types.Callable([]types.Parameter{{Type: types.Bool}}, types.Bool)
	return &Program{Templates: []Template{{Signature: poly}, {Parent: 1, Owner: owner, Signature: remaining, Instances: map[types.ID]uint32{fn.ID(): 0}}}, Functions: []Function{{Signature: fn, Template: 2}}, TypeTargets: []*types.Type{fn, types.U8}}
}

func TestTemplateTables(t *testing.T) {
	p := templateFixture(t)
	if err := p.validateTemplates(); err != nil {
		t.Fatal(err)
	}
	for _, change := range []func(*Program){
		func(p *Program) { p.Templates[0].Captures = make([]uint32, MaxSlots+1) },
		func(p *Program) { p.Templates[1].Parent = 2 },
		func(p *Program) { p.Templates[1].Parent = 0 },
		func(p *Program) { p.Templates[1].Captures = []uint32{1} },
		func(p *Program) { p.Templates[0].Signature = types.I64 },
		func(p *Program) { p.Templates[1].Owner = nil },
		func(p *Program) { p.Functions = nil },
		func(p *Program) { p.Functions[0].Template = 1 },
		func(p *Program) { p.Functions[0].Signature = types.Text },
	} {
		bad := templateFixture(t)
		change(bad)
		if bad.validateTemplates() == nil {
			t.Fatal("invalid template accepted")
		}
	}
}

func TestTemplateOperandKinds(t *testing.T) {
	p := templateFixture(t)
	for _, inst := range []Instruction{{BindOwner, 1}, {MakeTemplate, 0}, {ResolveGeneric, 0}, {NumericParser, 1}} {
		if err := p.validateOperand(inst, 0, 1); err != nil {
			t.Fatal(inst, err)
		}
		inst.Arg ^= 1
		if p.validateOperand(inst, 0, 1) == nil {
			t.Fatal("wrong target", inst)
		}
	}
}
