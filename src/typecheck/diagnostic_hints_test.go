package typecheck_test

import "testing"

func TestMigrationHints(t *testing.T) {
	for _, tc := range []struct{ source, hint string }{
		{"[]", "annotate the array element type"},
		{"{}", "annotate the HashMap key and value types"},
		{"[10][0]+2", "handle None with match"},
		{"[fn(){42}][0]()", "handle None with match"},
		{"let mut n:String|i64=\"a\";n+1", "operator + is not defined"},
		{"fn f(g){g(42)}", "annotate callable parameters"},
	} {
		t.Run(tc.source, func(t *testing.T) { reject(t, tc.source, tc.hint) })
	}
	s := associatedModuleSession()
	rejectAssociatedType(t, s, `let m=import("lib.mk");m["P"]`, "access module exports with .name")
}
