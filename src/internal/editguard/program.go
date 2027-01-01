// Package editguard detects accidental changes to in-process edit artifacts.
// Its checksums are neither persistent identifiers nor authentication tags.
package editguard

import (
	"cmp"
	"hash/maphash"
	"maps"
	"math"
	"monkey-go/src/bytecode"
	"slices"
)

var seed = maphash.MakeSeed()

// Program checksums the bytecode and its tables. Shared immutable metadata
// (including source snapshots, types and contracts) is checked by identity.
func Program(p *bytecode.Program) uint64 {
	if p == nil {
		return 0
	}
	var h maphash.Hash
	h.SetSeed(seed)
	maphash.WriteComparable(&h, p.Version)
	size(&h, len(p.Code), p.Code == nil)
	_, _ = h.Write(p.Code)
	sequence(&h, p.Constants, literal)
	Values(&h, p.Spans)
	Table(&h, p.CallNames)
	Values(&h, p.MacroSites)
	maphash.WriteComparable(&h, p.Slots)
	sequence(&h, p.Functions, function)
	sequence(&h, p.Templates, template)
	Values(&h, p.TypeTargets)
	sequence(&h, p.Patterns, pattern)
	sequence(&h, p.Records, record)
	sequence(&h, p.RecordPaths, recordPath)
	Values(&h, p.Enums)
	sequence(&h, p.Matches, match)
	Values(&h, p.DynamicPacks)
	Values(&h, p.DynamicCalls)
	Values(&h, p.Modules)
	return h.Sum64()
}

// Values writes a framed sequence using Go equality semantics. Encode floating
// point data as bits first to preserve signed zero and stable NaN payloads.
func Values[T comparable](h *maphash.Hash, values []T) {
	size(h, len(values), values == nil)
	for _, value := range values {
		maphash.WriteComparable(h, value)
	}
}

// Table writes a framed map in key order, independent of iteration order.
// As with Values, use bit representations for floating point data.
func Table[K cmp.Ordered, V comparable](h *maphash.Hash, table map[K]V) {
	size(h, len(table), table == nil)
	for _, key := range slices.Sorted(maps.Keys(table)) {
		maphash.WriteComparable(h, key)
		maphash.WriteComparable(h, table[key])
	}
}

func size(h *maphash.Hash, n int, isNil bool) {
	if isNil {
		n = -1
	}
	maphash.WriteComparable(h, n)
}

func sequence[T any](h *maphash.Hash, values []T, write func(*maphash.Hash, T)) {
	size(h, len(values), values == nil)
	for _, value := range values {
		write(h, value)
	}
}

func literal(h *maphash.Hash, l bytecode.Literal) {
	bits := math.Float64bits(l.Float)
	l.Float = 0 // Never pass NaN to Go's randomized float hash.
	maphash.WriteComparable(h, l)
	maphash.WriteComparable(h, bits)
}

func function(h *maphash.Hash, f bytecode.Function) {
	maphash.WriteComparable(h, f.Display)
	maphash.WriteComparable(h, f.Signature)
	maphash.WriteComparable(h, f.Entry)
	maphash.WriteComparable(h, f.End)
	maphash.WriteComparable(h, f.Slots)
	maphash.WriteComparable(h, f.Arity)
	Values(h, f.Captures)
	Values(h, f.ByName)
	maphash.WriteComparable(h, f.Thunk)
	maphash.WriteComparable(h, f.Template)
}

func template(h *maphash.Hash, t bytecode.Template) {
	maphash.WriteComparable(h, t.Display)
	Values(h, t.Captures)
	maphash.WriteComparable(h, t.Signature)
	maphash.WriteComparable(h, t.Parent)
	maphash.WriteComparable(h, t.Owner)
	Table(h, t.Instances)
}

func pattern(h *maphash.Hash, p bytecode.PatternPlan) {
	Values(h, p)
}

func record(h *maphash.Hash, r bytecode.RecordPlan) {
	maphash.WriteComparable(h, r.Layout)
	Values(h, r.Fields)
}

func recordPath(h *maphash.Hash, p bytecode.RecordPath) {
	maphash.WriteComparable(h, p.Slot)
	Values(h, p.Steps)
}

func match(h *maphash.Hash, m bytecode.MatchPlan) {
	pattern(h, m.Steps)
	maphash.WriteComparable(h, m.Literals)
}
