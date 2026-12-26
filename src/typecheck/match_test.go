package typecheck_test

import (
	"monkey-go/src/diagnostic"
	"monkey-go/src/engine"
	"testing"
)

func TestNoneWarningDistinguishesSameNamedBindings(t *testing.T) {
	const source = `match some(1) { none => none.unwrapOr(0) };
match some(2) { none => 0 };
match some(3) { None => 0, none => 1 }`
	result := engine.AnalyzeTypes("typed.mk", source)
	if len(result.Diagnostics) != 0 || result.Next == nil {
		t.Fatalf("expected valid matches, got %+v", result.Diagnostics)
	}
	if len(result.Warnings) != 1 {
		t.Fatalf("expected one warning, got %+v", result.Warnings)
	}
	w := result.Warnings[0]
	if w.Kind != diagnostic.Warning || w.Span.Start.Line != 2 {
		t.Fatalf("expected a warning on the second match, got %+v", w)
	}
}

func TestTypedTaggedPatternMatching(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"let x: Option<i64> = some(1); match x { Some(v) => v + 1, None => 0 }", "i64"},
		{"let x: Result<i64,String> = err(\"bad\"); match x { Ok(v) => v, Err(e) => e.len() }", "i64"},
		{"let x: Option<Option<i64>> = some(none()); match x { Some(Some(v)) => v, Some(None) => 0, None => -1 }", "i64"},
		{"let x: Result<Option<i64>,String> = ok(some(1)); match x { Ok(Some(v)) => v, Ok(None) => 0, Err(_) => 0 }", "i64"},
		{"let x = [1][0]; match x { None => 0, v => v + 1 }", "i64"},
		{"let x = [1][0]; match x { None => 0, v => x + v }", "i64"},
		{"let x: i64 | String = 1; match x { v => v }", "Union<String,i64>"},
		{"match 1 { _ => 42 }", "i64"},
		{"match ok(1) { Ok(v) => v }", "i64"},
		{"match none() { None => 0 }", "i64"},
		{"let x: Option<i64> = none(); let n: f64 = match x { Some(_) => 1, None => 2 }; n", "f64"},
		{"let f = fn(x: Option<i64>) -> i64 { match x { Some(v) => { return v; }, None => { return 0; } } }; f(none())", "i64"},
		{"let x = 1; match some(2) { Some(x) => x, None => 0 }; x", "i64"},
		{"let m = macro(x) { match x { Some(v) => v + 1, None => 0 } }; m(some(1))", "i64"},
		{"let f = fn() -> i64 { let mut x: i64 | None = 1; match x { None => 0, v => x + v } }; f()", "i64"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
}

func TestConditionalPatternTypes(t *testing.T) {
	checkType(t, "if let Some(x)=some(1) { x }", "Unit")
	checkType(t, "let x=[1][0]; if let None=x {0} else {x+1}", "i64")
	checkType(t, "let mut i=0; while let Some(x)=[1].get(i) {i+=x}", "Unit")
	checkType(t, "let x:Option<i64>=none(); if let Some(y)=x {y} else {42}", "i64")
	for _, keyword := range []string{"if", "while"} {
		reject(t, keyword+" let Some(x)=42 {x}", "incompatible match pattern")
		reject(t, keyword+" let (x,y)=(1,2) {x}", "pattern that can fail")
		reject(t, keyword+" let Some(x)=some(1) {x=0}", "immutable binding")
		reject(t, keyword+" let Some(x)=some(1) {x}; x", "identifier not found")
	}
	reject(t, "if let Some(x)=some(1) {x} else {x}", "identifier not found")
	reject(t, "while let Some(x)=missing() {x}", "identifier not found")
}

func TestTaggedPatternCoverageAndScopes(t *testing.T) {
	for _, tc := range []struct{ source, message string }{
		{"match some(1) { Some(x) => x }", "non-exhaustive match"},
		{"let x: Option<Option<i64>> = none(); match x { Some(Some(v)) => v, None => 0 }", "non-exhaustive match"},
		{"match some(1) { _ => 0, Some(x) => x }", "unreachable or incompatible"},
		{"match some(1) { Some(x) => x, Some(y) => y, None => 0 }", "unreachable or incompatible"},
		{"match ok(1) { Ok(x) => x, Err(_) => 0 }", "unreachable or incompatible"},
		{"match 1 { Some(x) => x, _ => 0 }", "unreachable or incompatible"},
		{"match some(1) { Some(x) => x, None => 0 }; x", "identifier not found"},
		{"match some(1) { Some(x) => { x = 2; }, None => 0 }", "immutable binding"},
		{"match some(\"s\") { Some(x) => x + 1, None => 0 }", "operator + is not defined"},
		{"match (1 + true) { _ => 0 }", "operator + is not defined"},
		{"match if (true) { return 42; } { _ => 0 }", "match subject has no normal value"},
		{"let f = fn() { let mut x: i64 | None = 1; match x { None => 0, v => { x = none(); x + 1 } } }; f()", "operator + is not defined"},
		{"let y = [1][0]; match some(1) { Some(v) => { if (y == none()) { return 0; }; v }, None => 0 }; y + 1", "operator + is not defined"},
	} {
		t.Run(tc.source, func(t *testing.T) { reject(t, tc.source, tc.message) })
	}
}
