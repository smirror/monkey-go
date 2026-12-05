package typecheck_test

import "testing"

func TestTypedTaggedPatternMatching(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"let x: Option[i64] = some(1); match x { Some(v) => v + 1, None => 0 }", "i64"},
		{"let x: Result[i64,String] = err(\"bad\"); match x { Ok(v) => v, Err(e) => e.len() }", "i64"},
		{"let x: Option[Option[i64]] = some(none()); match x { Some(Some(v)) => v, Some(None) => 0, None => -1 }", "i64"},
		{"let x: Result[Option[i64],String] = ok(some(1)); match x { Ok(Some(v)) => v, Ok(None) => 0, Err(_) => 0 }", "i64"},
		{"let x = [1][0]; match x { None => 0, v => v + 1 }", "i64"},
		{"let x = [1][0]; match x { None => 0, v => x + v }", "i64"},
		{"let x: i64 | String = 1; match x { v => v }", "Union[String,i64]"},
		{"match 1 { _ => 42 }", "i64"},
		{"match ok(1) { Ok(v) => v }", "i64"},
		{"match none() { None => 0 }", "i64"},
		{"let x: Option[i64] = none(); let n: f64 = match x { Some(_) => 1, None => 2 }; n", "f64"},
		{"let f = fn(x: Option[i64]) -> i64 { match x { Some(v) => { return v; }, None => { return 0; } } }; f(none())", "i64"},
		{"let x = 1; match some(2) { Some(x) => x, None => 0 }; x", "i64"},
		{"let m = macro(x) { match x { Some(v) => v + 1, None => 0 } }; m(some(1))", "i64"},
		{"let f = fn() -> i64 { let mut x: i64 | None = 1; match x { None => 0, v => x + v } }; f()", "i64"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
}

func TestTaggedPatternCoverageAndScopes(t *testing.T) {
	for _, tc := range []struct{ source, message string }{
		{"match some(1) { Some(x) => x }", "non-exhaustive match"},
		{"let x: Option[Option[i64]] = none(); match x { Some(Some(v)) => v, None => 0 }", "non-exhaustive match"},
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
