package vmedit

import "testing"

func TestEditCorruptFullConstant(t *testing.T) {
	files := map[string]string{"main.mk": `42`}
	want := referenceEdit(t, files)
	var s EditSession
	check := func(hits int) {
		t.Helper()
		r := s.Run(EditRequest{Entry: "main.mk", Files: files})
		got := observeEdit(r.Type, r.Value, r.Diagnostics)
		if got != want || len(r.Stats.ReusedCode) != hits {
			t.Fatalf("got %+v hits=%d, want %+v hits=%d", got, len(r.Stats.ReusedCode), want, hits)
		}
	}
	check(0)
	s.program.Constants[0].Integer = 99
	check(0)
	check(1)
}
