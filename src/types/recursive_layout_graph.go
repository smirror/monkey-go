package types

import (
	"fmt"
	"slices"
)

// Even finite permutations can create factorially many applications.
// Bound validation work by distinct descriptors, rather than rejecting
// every change of type argument or trusting a recursive stack to finish.
const maxRecursiveLayoutNodes = 8192
const maxRecursiveLayoutIDBytes = 65536

func collectLayouts(roots []*Type, limit int) (map[ID]*Type, error) {
	graph := make(map[ID]*Type)
	pending := slices.Clone(roots)
	for len(pending) != 0 {
		last := len(pending) - 1
		t := pending[last]
		pending = pending[:last]
		if t == nil {
			continue
		}
		if graph[t.ID()] != nil {
			continue
		}
		if exceedsLayoutBudget(t, len(graph), limit) {
			return nil, fmt.Errorf("recursive nominal layout exceeds validation limit")
		}
		graph[t.ID()] = t
		pending = append(pending, layoutChildren(t)...)
	}
	return graph, nil
}

// Symbolic generic roots are included only for recursively connected
// families. A changed-argument edge can lead to a cycle without returning
// to the initial symbolic application (e.g. A<T> -> A<i64> -> A<i64>).
// Do not mistake that transient root for a nonrecursive declaration.
func requiresFiniteRoot(t *Type) bool {
	if t.nominal != nil {
		return true
	}
	return recursiveLayout(t)
}

func exceedsLayoutBudget(t *Type, count, limit int) bool {
	return count >= limit || len(t.ID()) > maxRecursiveLayoutIDBytes
}
