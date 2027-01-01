package engine

import (
	"hash/maphash"
	"monkey-go/src/internal/editguard"
	"monkey-go/src/typecheck"
)

var manifestSeed = maphash.MakeSeed()

// Seal a single association, not separate checksums of sources and results.
// Two independently valid snapshots can have different types, locations or
// implementations. The entry has no module plan to check its identity against.
// Checked syntax and types are immutable; bind their references, not a walk
// of the entire semantic graph. Exact source and import comparisons still
// determine reuse after checking the manifest.
func (i *editImage) fingerprint() uint64 {
	var h maphash.Hash
	h.SetSeed(manifestSeed)
	maphash.WriteComparable(&h, i.key)
	maphash.WriteComparable(&h, i.exactOnly)
	maphash.WriteComparable(&h, i.uncacheable)
	maphash.WriteComparable(&h, i.sourceBytes)
	writeEditResult(&h, i.root)
	editguard.Values(&h, i.modules)
	for _, name := range i.order {
		u := i.units[modulePath(name)]
		maphash.WriteComparable(&h, name)
		maphash.WriteComparable(&h, u.text)
		editguard.Values(&h, u.imports)
		maphash.WriteComparable(&h, u.plan)
		if u.plan != nil {
			writeEditResult(&h, u.plan.checked)
		}
	}
	return h.Sum64()
}

func writeEditResult(h *maphash.Hash, result *typecheck.Result) {
	maphash.WriteComparable(h, result)
	maphash.WriteComparable(h, result.Type)
	maphash.WriteComparable(h, result.Analysis)
	maphash.WriteComparable(h, result.Next)
	maphash.WriteComparable(h, len(result.Diagnostics))
}
