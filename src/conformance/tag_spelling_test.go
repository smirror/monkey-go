package conformance

import (
	"strings"
	"testing"
)

func TestTagSpellings(t *testing.T) {
	for _, tc := range []struct{ name, source string }{
		{"qualified option", `match Option.Some(42) { Option.Some(x) => x, Option.None => 0 }`},
		{"short option", `match some(42) { Some(x) => x, None => 0 }`},
		{"empty", `let x: Option<i64> = none(); match x { Some(_) => 0, None => 42 }`},
		{"qualified empty", `let x: Option<i64> = Option.None; match x { Option.None => 42, Option.Some(_) => 0 }`},
		{"empty call", `let x: Option<i64> = Option.None(); match x { Option.None() => 42, Some(_) => 0 }`},
		{"short result", `let r: Result<i64, i64> = ok(42); match r { Ok(x) => x, Err(_) => 0 }`},
		{"qualified result", `let r: Result<i64, i64> = Result.Err(42); match r { Result.Ok(_) => 0, Result.Err(e) => e }`},
		{"typed construction", `match Option<i64>.Some(42) { Option.Some(x) => x, None => 0 }`},
		{"shadowed constructor", `fn some(x) { x + 1 }; match Option.Some(some(41)) { Some(x) => x, None => 0 }`},
		{"ordinary names", `fn Some(x) { x + 1 }; fn Ok(x) { x + 1 }; fn Err(x) { x + 1 }; let None = 39; Some(Ok(Err(None)))`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkValue(t, tc.source, "42")
			checkValue(t, formatted(t, "tag.mk", tc.source), "42")
		})
	}
}

func TestQualifiedTagDiagnostics(t *testing.T) {
	for _, tc := range []struct{ source, tag, hint string }{
		{`match v { Option<i64>.Some(x) => x, None => 0 }`, "Some", "'Option.Some' without type arguments"},
		{`match v { Result<i64, String>.Err(e) => 0, Ok(x) => x }`, "Err", "'Result.Err' without type arguments"},
		{`match v { Option.Ok(x) => x, None => 0 }`, "Ok", "'Option.Some' or 'Option.None'"},
		{`match v { Option.none() => 0, Some(x) => x }`, "none", "'Option.None'"},
		{`if let Result.ok(x) = v { x }`, "ok", "'Result.Ok'"},
		{`while let Result.err(e) = v { break }`, "err", "'Result.Err'"},
	} {
		got := compareChecked(t, tc.source)
		if len(got.Diagnostics) != 1 {
			t.Fatalf("%s: expected one diagnostic, got %+v", tc.source, got)
		}
		d := got.Diagnostics[0]
		if d.Column != strings.Index(tc.source, tc.tag)+1 || !strings.Contains(d.Message, tc.hint) {
			t.Errorf("%s: %+v", tc.source, d)
		}
	}
}
