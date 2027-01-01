package editguard

import (
	"math"
	"math/big"
	"monkey-go/src/bytecode"
	"monkey-go/src/fixedint"
	"monkey-go/src/token"
	"monkey-go/src/types"
	"testing"
)

func fixture() *bytecode.Program {
	return &bytecode.Program{
		Code:         []byte{1, 2, 3},
		Constants:    []bytecode.Literal{{Kind: types.Float, Float: math.NaN()}},
		Spans:        []token.Span{{Source: new(token.Source)}},
		CallNames:    map[int]string{1: "a", 2: "b", 3: "c"},
		MacroSites:   []bytecode.MacroSite{{}},
		Functions:    []bytecode.Function{{Captures: []uint32{1}, ByName: []bool{false}}},
		Templates:    []bytecode.Template{{Captures: []uint32{1}, Instances: map[types.ID]uint32{"x": 1, "y": 2, "z": 3}}},
		TypeTargets:  []*types.Type{new(types.Type)},
		Patterns:     []bytecode.PatternPlan{{{Arg: 1}}},
		Records:      []bytecode.RecordPlan{{Layout: new(types.Type), Fields: []string{"a"}}},
		RecordPaths:  []bytecode.RecordPath{{Steps: []uint32{1}}},
		Enums:        []bytecode.EnumPlan{{}},
		Matches:      []bytecode.MatchPlan{{Steps: bytecode.PatternPlan{{Arg: 1}}}},
		DynamicPacks: []bytecode.DynamicPackPlan{{Contract: new(types.Interface)}},
		DynamicCalls: []bytecode.DynamicCallPlan{{}},
		Modules:      []bytecode.ModulePlan{{}},
	}
}

func check(t *testing.T, ok bool, message string, args ...any) {
	t.Helper()
	if !ok {
		t.Errorf(message, args...)
	}
}

func TestProgramStable(t *testing.T) {
	p := fixture()
	want := Program(p)
	p.CallNames = map[int]string{3: "c", 2: "b", 1: "a"}
	p.Templates[0].Instances = map[types.ID]uint32{"z": 3, "y": 2, "x": 1}
	for range 100 {
		check(t, Program(p) == want, "checksum changed with equal maps and identical NaN bits")
	}
}

func TestProgramChanges(t *testing.T) {
	for name, change := range map[string]func(*bytecode.Program){
		"version":          func(p *bytecode.Program) { p.Version++ },
		"code":             func(p *bytecode.Program) { p.Code[1]++ },
		"integer":          func(p *bytecode.Program) { p.Constants[0].Integer++ },
		"text":             func(p *bytecode.Program) { p.Constants[0].Text = "new" },
		"descriptor":       func(p *bytecode.Program) { p.Constants[0].Descriptor = types.F32 },
		"span":             func(p *bytecode.Program) { p.Spans[0].End.Offset++ },
		"source":           func(p *bytecode.Program) { p.Spans[0].Source = new(token.Source) },
		"call name":        func(p *bytecode.Program) { p.CallNames[2] = "new" },
		"macro frame":      func(p *bytecode.Program) { p.MacroSites[0].Frame.Name = "new" },
		"slots":            func(p *bytecode.Program) { p.Slots++ },
		"entry address":    func(p *bytecode.Program) { p.Functions[0].Entry++ },
		"capture":          func(p *bytecode.Program) { p.Functions[0].Captures[0]++ },
		"by name":          func(p *bytecode.Program) { p.Functions[0].ByName[0] = true },
		"template capture": func(p *bytecode.Program) { p.Templates[0].Captures[0]++ },
		"instance":         func(p *bytecode.Program) { p.Templates[0].Instances["x"]++ },
		"target":           func(p *bytecode.Program) { p.TypeTargets[0] = new(types.Type) },
		"pattern":          func(p *bytecode.Program) { p.Patterns[0][0].Arg++ },
		"layout":           func(p *bytecode.Program) { p.Records[0].Layout = new(types.Type) },
		"field":            func(p *bytecode.Program) { p.Records[0].Fields[0] = "new" },
		"path":             func(p *bytecode.Program) { p.RecordPaths[0].Steps[0]++ },
		"enum":             func(p *bytecode.Program) { p.Enums[0].Variant = "new" },
		"match":            func(p *bytecode.Program) { p.Matches[0].Steps[0].Arg++ },
		"contract":         func(p *bytecode.Program) { p.DynamicPacks[0].Contract = new(types.Interface) },
		"dynamic call":     func(p *bytecode.Program) { p.DynamicCalls[0].Name = "new" },
		"module":           func(p *bytecode.Program) { p.Modules[0].End++ },
	} {
		p := fixture()
		before := Program(p)
		change(p)
		check(t, Program(p) != before, "missed change to %s", name)
	}
}

func TestLiteralBits(t *testing.T) {
	wide, _ := fixedint.FromBig(new(big.Int).Lsh(big.NewInt(1), 100))
	seen := map[uint64]bool{}
	for _, l := range []bytecode.Literal{
		{}, {Float: math.Copysign(0, -1)},
		{Float: math.Float64frombits(0x7ff8000000000001)},
		{Float: math.Float64frombits(0x7ff8000000000002)},
		{FixedInteger: wide}, {FixedInteger: wide.Neg()}, {FixedInteger: fixedint.FromInt64(1)},
	} {
		sum := Program(&bytecode.Program{Constants: []bytecode.Literal{l}})
		check(t, !seen[sum], "lost literal bits: %+v", l)
		seen[sum] = true
	}
}

func TestNestedBoundaries(t *testing.T) {
	steps := bytecode.PatternPlan{{Arg: 1}, {Arg: 2}, {Arg: 3}}
	p := &bytecode.Program{Patterns: []bytecode.PatternPlan{steps[:1], steps[1:]}}
	before := Program(p)
	p.Patterns = []bytecode.PatternPlan{steps[:2], steps[2:]}
	if Program(p) == before {
		t.Fatal("lost pattern boundaries")
	}
}
