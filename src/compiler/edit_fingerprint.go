package compiler

import (
	"hash/maphash"
	"monkey-go/src/internal/editguard"
)

// A prefix is not a standalone Program: relinking also depends on table
// boundaries, binding-to-slot maps and the work queue. Hash their contents,
// using identity only for immutable checked snapshots and syntax nodes.
var checkpointSeed = maphash.MakeSeed()

func (e *editCheckpoint) fingerprint() uint64 {
	var h maphash.Hash
	h.SetSeed(checkpointSeed)
	maphash.WriteComparable(&h, editguard.Program(&e.program))
	for _, m := range e.marks {
		m.writeTo(&h)
	}
	for _, q := range e.queued {
		q.writeTo(&h)
	}
	return h.Sum64()
}

func (m editMark) writeTo(h *maphash.Hash) {
	maphash.WriteComparable(h, m.tables)
	u := m.unit
	if u == nil {
		return
	}
	maphash.WriteComparable(h, u.source)
	maphash.WriteComparable(h, u.index)
	editguard.Table(h, u.slots)
	editguard.Table(h, u.methods)
	editguard.Table(h, u.exports)
	// Generic templates are not admitted to a checkpoint.
	maphash.WriteComparable(h, len(u.templates))
}

func (q queuedFunction) writeTo(h *maphash.Hash) {
	maphash.WriteComparable(h, q.checked)
	maphash.WriteComparable(h, q.moduleID)
	maphash.WriteComparable(h, q.node)
	maphash.WriteComparable(h, q.frame)
	editguard.Values(h, q.params)
	editguard.Values(h, q.captures)
	maphash.WriteComparable(h, q.body)
	maphash.WriteComparable(h, q.expr)
	editguard.Table(h, q.substitution)
}
