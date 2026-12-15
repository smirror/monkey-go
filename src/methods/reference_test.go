package methods

import (
	"maps"
	"os"
	"regexp"
	"slices"
	"testing"
)

func TestIntrinsicReferenceNames(t *testing.T) {
	data, err := os.ReadFile("../../docs/reference/intrinsic-methods.md")
	if err != nil {
		t.Fatal(err)
	}
	got := referenceMethods(data)
	want := slices.Sorted(maps.Keys(operations))
	if !slices.Equal(got, want) {
		t.Errorf("intrinsic method names\nreference: %v\nimplementation: %v", got, want)
	}
}

// Read only the method column. Prose can mention retired names and links
// in the receiver column also contain parentheses.
func referenceMethods(data []byte) []string {
	rows := regexp.MustCompile(`(?m)^\|[^|\n]+\|([^|\n]+)\|$`)
	name := regexp.MustCompile(`\b([a-zA-Z_][a-zA-Z0-9_]*)\(`)
	seen := make(map[string]bool)
	for _, row := range rows.FindAllSubmatch(data, -1) {
		for _, match := range name.FindAllSubmatch(row[1], -1) {
			seen[string(match[1])] = true
		}
	}
	return slices.Sorted(maps.Keys(seen))
}
