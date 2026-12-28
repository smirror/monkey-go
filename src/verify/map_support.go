package verify

import (
	"monkey-go/src/types"
	"slices"
)

// A nil support means unknown. Literal candidates (even an empty list)
// cover every possibly present key. Symbolic supports instead cache exact
// projections, so only aliases may share them, never updates or deletions.
type mapSupport struct {
	keys    []string
	ordered []string          // share the sorting network across views and aliases
	views   map[string]string // non-nil for finite maps without a candidate list
}

func (e *encoder) withSymbolicMap(out term) term {
	e.mapSupports[out.value] = &mapSupport{views: make(map[string]string)}
	return out
}

// Only direct inputs have the runtime finiteness guarantee here. In
// particular a selector applied to an absent payload can denote any array.
func (e *encoder) mapInput(arg term) term {
	t := types.ScalarBase(arg.typ)
	if t.Kind() == types.HashMap && types.ScalarBase(t.Arguments()[0]).Kind() != types.Boolean {
		return e.withSymbolicMap(arg)
	}
	return arg
}

// Compact identical terms so repeated merges cannot double the list.
// Different terms may still denote the same key at run time.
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
	if support.views != nil {
		return e.withSymbolicMap(out)
	}
	if len(added) == 0 {
		e.mapSupports[out.value] = support
		return out
	}
	return e.withMapKeys(out, support.keys, added)
}

func (e *encoder) joinMapKeys(out, left, right term) term {
	a, b := e.mapSupports[left.value], e.mapSupports[right.value]
	if a == nil || b == nil {
		return out
	}
	if a.views != nil || b.views != nil {
		return e.withSymbolicMap(out)
	}
	return e.withMapKeys(out, a.keys, b.keys)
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
