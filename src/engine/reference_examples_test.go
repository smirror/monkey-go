package engine

import (
	"os"
	"strings"
	"testing"
)

func TestReferenceExamples(t *testing.T) {
	for _, example := range []struct {
		page, heading, want string
	}{
		{"dense-tensor", "### Choosing a union member", "true"},
		{"ref-types", "# Shared state and value semantics", "(1, 2, 1)"},
		{"hashmap-order", "# HashMap literal evaluation and enumeration", "(231425, [(1, 4), (2, 5)])"},
		{"struct-patterns", "## Execution engines", "(42, 40)"},
		{"intrinsic-methods", "# Intrinsic receiver methods", "([(a, 1), (b, 2)], [3, 4], Some(6), 2)"},
		{"standard-library", "### String predicates", "[src/main.mk]"},
		{"pattern-matching", "## Match guards", "42"},
	} {
		t.Run(example.page, func(t *testing.T) {
			data, err := os.ReadFile("../../docs/reference/" + example.page + ".md")
			if err != nil {
				t.Fatal(err)
			}
			_, section, found := strings.Cut(string(data), example.heading+"\n")
			_, code, opened := strings.Cut(section, "```monkey\n")
			source, _, closed := strings.Cut(code, "\n```")
			if !found || !opened || !closed {
				t.Fatalf("missing Monkey example under %s", example.heading)
			}
			executeTypedWant(t, NewSession(Options{Typed: true}), source, example.want)
		})
	}
}
