package compiler

import (
	"monkey-go/src/bytecode"
	"slices"
)

// One set of high-water marks per module. The module plan already records
// instruction and slot boundaries. No template tables cross a checkpoint.
type editTables struct {
	constants, macros, functions, targets    uint
	patterns, records, paths, enums, matches uint
	packs, calls                             uint
}

func tableLengths(p bytecode.Program) editTables {
	return editTables{
		uint(len(p.Constants)), uint(len(p.MacroSites)), uint(len(p.Functions)), uint(len(p.TypeTargets)),
		uint(len(p.Patterns)), uint(len(p.Records)), uint(len(p.RecordPaths)), uint(len(p.Enums)), uint(len(p.Matches)),
		uint(len(p.DynamicPacks)), uint(len(p.DynamicCalls)),
	}
}

func (t editTables) fit(p bytecode.Program) bool {
	limit := tableLengths(p)
	return t.constants <= limit.constants && t.macros <= limit.macros && t.functions <= limit.functions && t.targets <= limit.targets && t.fitPlans(limit)
}

func (t editTables) fitPlans(limit editTables) bool {
	return t.patterns <= limit.patterns && t.records <= limit.records && t.paths <= limit.paths && t.enums <= limit.enums && t.matches <= limit.matches &&
		t.packs <= limit.packs && t.calls <= limit.calls
}

func (t editTables) prefix(p bytecode.Program, n int) bytecode.Program {
	plan := p.Modules[n-1]
	out := bytecode.Program{
		Version: p.Version, Slots: plan.EndSlot, Modules: slices.Clone(p.Modules[:n]),
		Spans: slices.Clone(p.Spans[:plan.End]), CallNames: prefixNames(p.CallNames, int(plan.End)),
		Constants: editSlice(p.Constants, t.constants), MacroSites: editSlice(p.MacroSites, t.macros),
		Functions: editSlice(p.Functions, t.functions), TypeTargets: editSlice(p.TypeTargets, t.targets),
		Patterns: editSlice(p.Patterns, t.patterns), Records: editSlice(p.Records, t.records),
		RecordPaths: editSlice(p.RecordPaths, t.paths), Enums: editSlice(p.Enums, t.enums),
		Matches: editSlice(p.Matches, t.matches), DynamicPacks: editSlice(p.DynamicPacks, t.packs),
		DynamicCalls: editSlice(p.DynamicCalls, t.calls),
	}
	isolateEditPlans(&out)
	return out
}

func editSlice[T any](items []T, n uint) []T {
	if n == 0 {
		return nil
	}
	return slices.Clone(items[:n])
}

func prefixNames(names map[int]string, end int) map[int]string {
	var out map[int]string
	for pc, name := range names {
		if pc >= end {
			continue
		}
		if out == nil {
			out = make(map[int]string)
		}
		out[pc] = name
	}
	return out
}

func isolateEditPlans(p *bytecode.Program) {
	for i, fn := range p.Functions {
		p.Functions[i].Captures = slices.Clone(fn.Captures)
		p.Functions[i].ByName = slices.Clone(fn.ByName)
	}
	for i, plan := range p.Patterns {
		p.Patterns[i] = slices.Clone(plan)
	}
	for i, plan := range p.Records {
		p.Records[i].Fields = slices.Clone(plan.Fields)
	}
	for i, plan := range p.RecordPaths {
		p.RecordPaths[i].Steps = slices.Clone(plan.Steps)
	}
	for i, plan := range p.Matches {
		p.Matches[i].Steps = slices.Clone(plan.Steps)
	}
}
