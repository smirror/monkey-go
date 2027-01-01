package vmedit

import "testing"

// Individually valid caches from different builds must not form a hit.
// The two diamond revisions even share an accepted entry analysis: only
// the leaf's checked snapshot and executable have changed.
func TestEditCachePairing(t *testing.T) {
	for _, tc := range []struct {
		name          string
		first, second map[string]string
	}{
		{"entry", map[string]string{"main.mk": "42"}, map[string]string{"main.mk": "true"}},
		{"dependency", editProject("none"), editProject("leaf")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var s EditSession
			compareEdit(t, &s, tc.first)
			previous := s.checker
			compareEdit(t, &s, tc.second)
			s.checker = previous
			got := compareEdit(t, &s, tc.first)
			if len(got.Stats.ReusedCode) != 0 {
				t.Fatal("unrelated image reused", got.Stats)
			}
			again := compareEdit(t, &s, tc.first)
			if len(again.Stats.Compiled) != 0 {
				t.Fatal("repaired pair missed", again.Stats)
			}
		})
	}
}
