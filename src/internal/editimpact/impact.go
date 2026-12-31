// Package editimpact compares resolved definition graphs across an edit.
package editimpact

import (
	"cmp"
	"maps"
	"slices"
)

type ID struct{ Module, Name string }

// Definition uses opaque fingerprints. Uses is a set of exact IDs; extraction
// must mark ambiguous bindings Unknown rather than guessing by name.
type Definition struct {
	Signature, Body string
	Uses            []ID
	Unknown         bool
	Kind            string
}

type Snapshot map[ID]Definition

type Impact struct {
	Check, Run []ID
	Reasons    map[ID]string
}

type consumers map[ID][]ID
type idSet map[ID]bool

// Compare lists affected surviving and added definitions, ordered by module
// then name. Reasons also records deleted roots. Either incomplete graph makes
// it unsafe to certify any definition as unaffected.
func Compare(before, after Snapshot) Impact {
	graph := consumers{}
	unknown := graph.index(before) || graph.index(after)
	reasons := changes(before, after, unknown)
	run := graph.closure(slices.Collect(maps.Keys(reasons)))
	var roots []ID
	for id := range run {
		if propagatesCheck(after[id].Kind, reasons[id]) {
			roots = append(roots, id)
		}
	}
	check := graph.closure(roots)
	return candidates(after, reasons, run, check)
}

func (g consumers) index(snapshot Snapshot) bool {
	for id, def := range snapshot {
		if def.Unknown || !g.link(snapshot, id, def.Uses) {
			return true
		}
	}
	return false
}

func (g consumers) link(snapshot Snapshot, consumer ID, dependencies []ID) bool {
	for _, dep := range dependencies {
		if _, ok := snapshot[dep]; !ok {
			return false
		}
		g[dep] = append(g[dep], consumer)
	}
	return true
}

func deletions(before, after Snapshot) map[ID]string {
	reasons := map[ID]string{}
	for id := range before {
		if _, ok := after[id]; !ok {
			reasons[id] = "deleted"
		}
	}
	return reasons
}

func changes(before, after Snapshot, unknown bool) map[ID]string {
	reasons := deletions(before, after)
	for id, def := range after {
		old, exists := before[id]
		if reason := difference(old, def, exists, unknown); reason != "" {
			reasons[id] = reason
		}
	}
	return reasons
}

const bodyChange = "body changed"

func difference(old, def Definition, exists, unknown bool) string {
	switch {
	case !exists:
		return "added"
	case unknown:
		return "unknown or unresolved dependency"
	case old.Kind != def.Kind:
		return "kind changed"
	case old.Signature != def.Signature:
		return "signature changed"
	case !maps.Equal(set(old.Uses), set(def.Uses)):
		return "dependencies changed"
	case old.Body != def.Body:
		return bodyChange
	}
	return ""
}

// Functions and modules shield consumers from implementation-only edits.
// Constants, macros, specializations, layouts, inline definitions and unrecognized
// kinds can expose even a transitive implementation change at check time.
func propagatesCheck(kind, reason string) bool {
	if kind != "function" && kind != "module" {
		return true
	}
	return reason != "" && reason != bodyChange
}

func set(ids []ID) idSet {
	seen := idSet{}
	for _, id := range ids {
		seen[id] = true
	}
	return seen
}

func (g consumers) closure(queue []ID) idSet {
	seen := set(queue)
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		for _, user := range g[id] {
			if !seen[user] {
				seen[user] = true
				queue = append(queue, user)
			}
		}
	}
	return seen
}

func candidates(after Snapshot, reasons map[ID]string, run, check idSet) Impact {
	out := Impact{Reasons: reasons}
	for _, id := range slices.SortedFunc(maps.Keys(run), compareID) {
		if _, exists := after[id]; !exists {
			continue
		}
		out.Run = append(out.Run, id)
		if reasons[id] != "" || check[id] {
			out.Check = append(out.Check, id)
		}
		if reasons[id] == "" {
			reasons[id] = dependencyReason(check[id])
		}
	}
	return out
}

func dependencyReason(check bool) string {
	if check {
		return "dependency requires recheck"
	}
	return "dependency implementation changed"
}

func compareID(a, b ID) int {
	return cmp.Or(cmp.Compare(a.Module, b.Module), cmp.Compare(a.Name, b.Name))
}
