package engine

import (
	"monkey-go/src/diagnostic"
	"testing"
)

func TestUncheckedFormat(t *testing.T) {
	s := NewSession(Options{})
	assertValue(t, s.Execute("ok.mk", `let fmt="04x";f"{42} "+42.format(fmt)`), "42 002a")
	for source, why := range map[string]string{
		`42.format("s")`:  "does not match",
		`42.format("%s")`: "invalid format",
		`42.format(3)`:    "must be STRING",
		`42.format()`:     "wrong number",
		`f"{[1]}"`:        "primitive scalar",
	} {
		checkDiagnostic(t, s.Execute("bad.mk", source), diagnostic.Runtime, why)
	}
}
