package conformance

import "testing"

func TestPythonImportStandard(t *testing.T) {
	checkValue(t, `import std.math as math
		import std.bytes as bytes
		from std.math import sqrt
		from std.math import sqrt as squareRoot;
		(math.sqrt(4.0), bytes.readU32BE(bytes.u32BE(42)), sqrt(9.0), squareRoot(16.0))`,
		"(Ok(2.0), Some(42), Ok(3.0), Ok(4.0))")
}

func TestPythonImportShadowing(t *testing.T) {
	checkValue(t, `let import = fn(x) { x }; import std.math as m; (import(42), m.sqrt(4.0))`, "(42, Ok(2.0))")
}

func TestPythonImportRejectsLegacyLoader(t *testing.T) {
	for _, source := range []string{`let math = import("std:math")`, `let load = import; load("utils.mk")`} {
		run := checkedPair(t, Case{Name: t.Name()})
		got := run(Step{File: "main.mk", Source: source})
		if len(got.Diagnostics) != 1 || got.Diagnostics[0].Kind != "semantic" {
			t.Fatalf("%s: %+v", source, got)
		}
	}
}

func TestPythonImportRelativeAndCached(t *testing.T) {
	runCheckedCase(t, Case{Name: "relative selective import", Entry: "app/main.mk", Modules: map[string]string{
		"app/utils.mk":      `from lib.values import answer; export let result=answer`,
		"app/lib/values.mk": `from base import value; export let answer=value`,
		"app/lib/base.mk":   `print("init"); export const value=42`,
	}, Steps: []Step{
		{File: "app/main.mk", Source: `import utils; utils.result`, Want: Outcome{Value: &Value{"INTEGER", "42"}, Stdout: "init\n"}},
		{File: "next.mk", Source: `from lib.base import value; value`, Want: Outcome{Value: &Value{"INTEGER", "42"}}},
	}})
}

func TestPythonImportMissingExport(t *testing.T) {
	run := checkedPair(t, Case{Name: "missing export", Modules: map[string]string{"utils.mk": `export const answer=42`}})
	got := run(Step{File: "main.mk", Source: `from utils import absent`})
	if len(got.Diagnostics) != 1 || got.Diagnostics[0].Kind != "type" {
		t.Fatal(got)
	}
	if got.Diagnostics[0].Message != "unknown field absent on module utils.mk" {
		t.Fatal(got)
	}
}
