package conformance

import (
	"bytes"
	"strings"
	"testing"

	"monkey-go/src/engine"
)

func TestExecutionModeMigration(t *testing.T) {
	fixture := Case{Name: "migration", Modules: map[string]string{"lib.mk": `export let n=42`}}
	for _, tc := range []struct{ name, source, unchecked, want string }{
		{"annotation", `let n:i64=42;n`, "type annotations require static checking", "42"},
		{"struct", `struct P{x:i64};P{x:42}.x`, "type declarations require static checking", "42"},
		{"enum", `enum E{A};match E.A{E.A=>42}`, "type declarations require static checking", "42"},
		{"constant", `const n=42;n`, "const declarations require static checking", "42"},
		{"propagation", `fn f()->Option<i64>{some(some(42)?)};f()`, "type annotations require static checking", "Some(42)"},
		{"embedded", `let m=import("std:math");m.sqrt(9.0)`, "standard modules require static checking", "Ok(3.0)"},
		{"field", `let lib=import("lib.mk");lib.n`, "field access requires RECORD", "42"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			step := Step{File: "main.mk", Source: tc.source}
			var out bytes.Buffer
			r := engine.NewSession(fixture.options(&out)).Execute(step.File, step.Source)
			if len(r.Diagnostics) != 1 || !strings.Contains(r.Diagnostics[0].Message, tc.unchecked) {
				t.Fatalf("unchecked: %+v", r.Diagnostics)
			}
			got := checkedPair(t, fixture)(step)
			if got.Value == nil || got.Value.Inspect != tc.want {
				t.Fatalf("checked: %+v", got)
			}
		})
	}
}

func TestUncheckedMigrationBoundaries(t *testing.T) {
	c := Case{Name: "migration", Modules: map[string]string{"lib.mk": `{"n":42}`}}
	var out bytes.Buffer
	s := engine.NewSession(c.options(&out))
	get := Step{File: "main.mk", Source: `let m=import("lib.mk");m["n"]`}
	if got := s.Execute(get.File, get.Source); got.Value == nil || got.Value.Inspect() != "42" {
		t.Fatal(got.Diagnostics)
	}
	if got := checkedPair(t, c)(get); len(got.Diagnostics) == 0 || !strings.Contains(got.Diagnostics[0].Message, "cannot index module") {
		t.Fatalf("missing migration diagnostic: %+v", got)
	}
	if got := s.Execute("plain.mk", `some(42)?`); len(got.Diagnostics) != 1 || !strings.Contains(got.Diagnostics[0].Message, "failure propagation requires static checking") {
		t.Fatal(got.Diagnostics)
	}
}

func TestShortModuleNamesKeepIdentity(t *testing.T) {
	checkValue(t, `let other_mod=import("std:time");let m=other_mod;let zone:m.Timezone=other_mod.utc;zone.minutes`, "0")
	got := compareChecked(t, `let m=import("std:time");type Zone m.Timezone;let z:Zone=m.utc`)
	if len(got.Diagnostics) == 0 || !strings.Contains(got.Diagnostics[0].Message, "cannot assign Timezone to Zone") {
		t.Fatal(got.Diagnostics)
	}
}
