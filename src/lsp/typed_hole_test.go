package lsp

import (
	"strings"
	"testing"
)

func TestTypedHolePublicationAndRepair(t *testing.T) {
	open := openText(`fn id<T>(x: T) -> T { ?body }`)
	fix := change{Range: spanFrom(position{0, 22}, position{0, 27}), Text: new("x")}
	edit := documentMessage("didChange", fields{"version": 2}, fields{"contentChanges": []change{fix}})
	out := exchange(t, initialize, open, edit, shutdown, exit)
	problems := diagnostics(t, out[1])
	if len(problems) != 1 {
		t.Fatal(problems)
	}
	problem := problems[0].(fields)
	if problem["severity"] != float64(1) {
		t.Fatalf("want error severity: %v", problem)
	}
	message := problem["message"].(string)
	if !strings.Contains(message, "typed hole ?body: expected T; in scope:") || !strings.Contains(message, "x: T") {
		t.Fatalf("missing expected type or binding: %q", message)
	}
	site := problem["range"].(fields)
	if site["start"].(fields)["character"] != float64(22) || site["end"].(fields)["character"] != float64(27) {
		t.Fatalf("wrong hole range: %v", site)
	}
	if after := diagnostics(t, out[2]); len(after) != 0 {
		t.Fatal(after)
	}
}
