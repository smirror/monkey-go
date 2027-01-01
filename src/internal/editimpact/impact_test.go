package editimpact

import (
	"maps"
	"slices"
	"testing"
)

func assertImpact(t *testing.T, got Impact, check, run []ID) {
	t.Helper()
	if !slices.Equal(got.Check, check) || !slices.Equal(got.Run, run) {
		t.Fatalf("got %+v; want Check %v, Run %v", got, check, run)
	}
	for _, id := range run {
		if got.Reasons[id] == "" {
			t.Errorf("no reason for %v", id)
		}
	}
}

func TestImplementationAndSurface(t *testing.T) {
	for _, kind := range []string{"function", "module"} {
		t.Run(kind, func(t *testing.T) {
			a, b, c := ID{"a", "f"}, ID{"b", "g"}, ID{"c", "h"}
			before := Snapshot{
				a:              {Kind: kind},
				b:              {Kind: kind, Uses: []ID{a, c}},
				c:              {Kind: kind, Uses: []ID{b}},
				{"other", "f"}: {Kind: kind},
			}
			after := maps.Clone(before)
			after[b] = Definition{Kind: kind, Uses: []ID{c, a, a}}
			assertImpact(t, Compare(before, after), nil, nil)
			all := []ID{a, b, c}
			after[a] = Definition{Kind: kind, Body: "new"}
			assertImpact(t, Compare(before, after), []ID{a}, all)
			after[a] = Definition{Kind: kind, Signature: "new"}
			assertImpact(t, Compare(before, after), all, all)
		})
	}
}

func TestCompileTimeConsumers(t *testing.T) {
	for _, kind := range []string{"constant", "macro", "specialization", "layout", "inline", "other"} {
		t.Run(kind, func(t *testing.T) {
			a, b, c, d := ID{"m", "a"}, ID{"m", "b"}, ID{"m", "c"}, ID{"m", "d"}
			before := Snapshot{
				a: {Kind: "function"},
				b: {Kind: "function", Uses: []ID{a}},
				c: {Kind: kind, Uses: []ID{b}},
				d: {Kind: "function", Uses: []ID{c}},
			}
			after := maps.Clone(before)
			after[c] = Definition{Kind: kind, Uses: []ID{b}, Body: "new"}
			assertImpact(t, Compare(before, after), []ID{c, d}, []ID{c, d})
			after[c] = before[c]
			after[a] = Definition{Kind: "function", Body: "new"}
			assertImpact(t, Compare(before, after), []ID{a, c, d}, []ID{a, b, c, d})
		})
	}
}

func TestRenameAndRebind(t *testing.T) {
	old, next, caller := ID{"m", "old"}, ID{"m", "new"}, ID{"m", "caller"}
	before := Snapshot{old: {Kind: "function"}, caller: {Kind: "function", Uses: []ID{old}}}
	after := Snapshot{next: before[old], caller: {Kind: "function", Uses: []ID{next}}}
	got := Compare(before, after)
	assertImpact(t, got, []ID{caller, next}, []ID{caller, next})
	if got.Reasons[old] != "deleted" || got.Reasons[next] != "added" {
		t.Fatalf("rename reasons: %v", got.Reasons)
	}
	before[next] = after[next]
	after[old] = before[old]
	assertImpact(t, Compare(before, after), []ID{caller}, []ID{caller})
	after[caller] = before[caller]
	after[old] = Definition{Kind: "inline"}
	assertImpact(t, Compare(before, after), []ID{caller, old}, []ID{caller, old})
}

func TestIncompleteEitherSide(t *testing.T) {
	a, b := ID{"a", "f"}, ID{"b", "f"}
	all := []ID{a, b}
	known := Snapshot{a: {Kind: "function"}, b: {Kind: "function"}}
	for _, def := range []Definition{
		{Kind: "function", Unknown: true},
		{Kind: "function", Uses: []ID{{Name: "f"}}},
		{Kind: "function", Uses: []ID{{Module: "missing", Name: "f"}}},
	} {
		bad := maps.Clone(known)
		bad[a] = def
		assertImpact(t, Compare(bad, bad), all, all)
		assertImpact(t, Compare(known, bad), all, all)
		assertImpact(t, Compare(bad, known), all, all)
	}
}
