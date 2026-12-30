package bytecode

import (
	"monkey-go/src/token"
	"monkey-go/src/types"
	"testing"
)

func moduleProgramFixture(t *testing.T) *Program {
	t.Helper()
	layout, err := types.NewModuleNamespace("lib.mk", nil)
	if err != nil {
		t.Fatal(err)
	}
	code, err := Encode([]Instruction{{Jump, 3}, {Constant, 0}, {ModuleFinish, 0}, {ModuleImport, 0}, {Halt, 0}})
	if err != nil {
		t.Fatal(err)
	}
	return &Program{Version: Version, Code: code, Spans: make([]token.Span, 5), Constants: []Literal{{Kind: types.Unit}},
		Modules: []ModulePlan{{Layout: layout, Entry: 1, End: 3}}}
}

func TestModuleRegionValidation(t *testing.T) {
	p := moduleProgramFixture(t)
	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, mutate := range []func(*Program){
		func(p *Program) { p.Modules[0].Layout = types.I64 },
		func(p *Program) { p.Modules[0].Entry = 0 },
		func(p *Program) { p.Modules[0].End = 99 },
		func(p *Program) { p.Modules[0].EndSlot = 1 },
		func(p *Program) { p.Modules[0].FirstSlot = 1 },
		func(p *Program) { p.Modules = append(p.Modules, p.Modules[0]) },
	} {
		q := moduleProgramFixture(t)
		mutate(q)
		if q.Validate() == nil {
			t.Fatal("invalid module region accepted")
		}
	}
}

func TestModuleRegionControlBoundaries(t *testing.T) {
	p := moduleProgramFixture(t)
	if p.validateJumpRegion(0, 1) == nil || p.validateJumpRegion(1, 3) == nil {
		t.Fatal("cross-region jump accepted")
	}
	if p.validateExit(Halt, 1) == nil || p.validateExit(Return, 1) == nil {
		t.Fatal("initializer exit accepted")
	}
	if _, err := p.validateModuleInstruction(Instruction{Op: ModuleFinish}, 3); err == nil {
		t.Fatal("misplaced finish accepted")
	}
	if _, err := p.validateModuleInstruction(Instruction{Op: ModuleImport, Arg: 1}, 3); err == nil {
		t.Fatal("invalid import operand accepted")
	}
}

func TestModuleRegionRejectsChangedEndpoints(t *testing.T) {
	p := moduleProgramFixture(t)
	for _, tc := range []struct {
		pc   int
		inst Instruction
	}{
		{0, Instruction{Op: Constant}}, {2, Instruction{Op: Return}},
	} {
		q := moduleProgramFixture(t)
		code, err := Encode([]Instruction{tc.inst})
		if err != nil {
			t.Fatal(err)
		}
		copy(q.Code[tc.pc*InstructionWidth:], code)
		if q.Validate() == nil {
			t.Fatal("changed module endpoint accepted")
		}
	}
	if p.Validate() != nil {
		t.Fatal("fixture changed")
	}
}
