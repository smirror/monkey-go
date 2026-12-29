package lsp

import (
	"strings"
	"testing"
)

func TestDeferDiagnosticsAndRepair(t *testing.T) {
	for _, tc := range []struct{ source, message string }{
		{`defer print(1)`, "defer"},
		{`fn f() { defer { 42 } }`, "Unit"},
	} {
		repair := change{Text: new(`fn f() { defer { print(42) } }`)}
		edit := documentMessage("didChange", fields{"version": 2}, fields{"contentChanges": []change{repair}})
		out := exchange(t, initialize, openText(tc.source), edit, shutdown, exit)
		problems := diagnostics(t, out[1])
		if len(problems) != 1 || !strings.Contains(problems[0].(fields)["message"].(string), tc.message) {
			t.Fatalf("%s: %v", tc.source, problems)
		}
		if remaining := diagnostics(t, out[2]); len(remaining) != 0 {
			t.Fatal(remaining)
		}
	}
}
