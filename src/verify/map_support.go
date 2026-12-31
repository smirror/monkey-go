package verify

import (
	"monkey-go/src/types"
	"slices"
)

// Each immutable list covers every possibly present key of a fresh SMT
// array. A known empty list and missing information are different. Compact
// identical terms to keep repeated merges from doubling the candidate set;
// different terms can still denote the same key at run time.
type mapSupport struct {
	keys    []string
	ordered []string // share the sorting network across views and aliases
}

func (e *encoder) withMapKeys(out term, groups ...[]string) term {
	key := types.ScalarBase(out.typ).Arguments()[0]
	if types.ScalarBase(key).Kind() != types.Boolean {
		keys := slices.Concat(groups...)
		slices.Sort(keys)
		e.mapSupports[out.value] = &mapSupport{keys: slices.Compact(keys)}
	}
	return out
}

// Deletion needs no new candidate: the final select checks presence.
func (e *encoder) inheritMapKeys(out, src term, added ...string) term {
	support := e.mapSupports[src.value]
	if support == nil {
		return out
	}
	if len(added) == 0 {
		e.mapSupports[out.value] = support
		return out
	}
	return e.withMapKeys(out, support.keys, added)
}

func (e *encoder) joinMapKeys(out, left, right term) term {
	if support := e.mapSupports[right.value]; support != nil {
		return e.inheritMapKeys(out, left, support.keys...)
	}
	return out
}

// Outside the right support the left array is already the result. Reading
// both original arrays also handles candidates that alias or were removed.
func (e *encoder) mergeFiniteRight(left, right term, keys []string) (term, error) {
	value := left.value
	for _, key := range keys {
		if err := e.charge(); err != nil {
			return term{}, err
		}
		entry := e.mergedEntry(left, right, key)
		value = e.define(e.sort(left.typ), app("store", value, key, entry))
	}
	out := e.result(left.typ, value, all(left.safe, right.safe))
	return e.joinMapKeys(out, left, right), nil
}

func (e *encoder) mergedEntry(left, right term, key string) string {
	r := app("select", right.value, key)
	return app("ite", e.mapOption(left.typ).test(1, r), r, app("select", left.value, key))
}
