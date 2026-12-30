package conformance

import (
	"strings"
	"testing"
)

func TestStringLiteralObservations(t *testing.T) {
	checkValue(t, `("\xC3\xA9"=="é", "\u{1f30f}".len(), f"\u{7b}{42}\x7D")`, "(true, 1, {42})")
	got := compareChecked(t, "print(`\\n{x}`);print(\"\\x41\")")
	if got.Stdout != "\\n{x}\nA\n" {
		t.Fatal(got)
	}
	for _, src := range []string{`"\x0"`, `f"\u{d800}"`, "`open"} {
		got := compareChecked(t, "print(1);"+src)
		if len(got.Diagnostics) == 0 || !strings.Contains(got.Diagnostics[0].Message, "string") {
			t.Errorf("%s: %v", src, got.Diagnostics)
		}
		if got.Stdout != "" {
			t.Fatalf("invalid program executed: %s", src)
		}
	}
}
