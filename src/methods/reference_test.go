package methods

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// Compare the method column only. Prose can name retired spellings and
// links in the receiver column also contain parentheses.
func TestIntrinsicReferenceNames(t *testing.T) {
	data, err := os.ReadFile("../../docs/reference/intrinsic-methods.md")
	if err != nil {
		t.Fatal(err)
	}
	documented := make(map[string]bool)
	name := regexp.MustCompile(`\b([a-zA-Z_][a-zA-Z0-9_]*)\(`)
	for line := range strings.SplitSeq(string(data), "\n") {
		if !strings.HasPrefix(line, "|") {
			continue
		}
		cells := strings.Split(line, "|")
		if len(cells) != 4 {
			t.Fatalf("invalid method row %q", line)
		}
		for _, match := range name.FindAllStringSubmatch(cells[2], -1) {
			if _, ok := Operation(match[1]); !ok {
				t.Errorf("unknown public method %s", match[1])
			}
			documented[match[1]] = true
		}
	}
	for method := range operations {
		if !documented[method] {
			t.Errorf("missing public method %s", method)
		}
	}
}
