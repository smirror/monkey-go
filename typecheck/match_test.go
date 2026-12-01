package typecheck_test

import "testing"

func TestTypedPatternMatching(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"let x: Option[i64] = some(1); match x { Some(v) => v + 1, None => 0 }", "i64"},
		{"let x: Result[i64,String] = err(\"bad\"); match x { Ok(v) => v, Err(e) => len(e) }", "i64"},
		{"let x: Option[Option[i64]] = some(none()); match x { Some(Some(v)) => v, Some(None) => 0, None => -1 }", "i64"},
		{"let x: Option[Bool] = some(true); match x { Some(true) => 1, Some(false) => 2, None => 0 }", "i64"},
		{"let x = [1][0]; match x { None => 0, v => v + 1 }", "i64"},
		{"let x: i64 | String = 1; match x { 1 => 1, \"s\" => 2, _ => 0 }", "i64"},
		{"match true { true => \"yes\", false => \"no\" }", "String"},
		{"match () { () => 1 }", "i64"},
		{"let x: Option[i64] = none(); let n: f64 = match x { Some(_) => 1, None => 2 }; n", "f64"},
		{"let f = fn(x: Option[i64]) -> i64 { match x { Some(v) => { return v; }, None => { return 0; } } }; f(none())", "i64"},
		{"let x = 1; match some(2) { Some(x) => x, None => 0 }; x", "i64"},
		{"let m = macro(x) { match x { Some(v) => v + 1, None => 0 } }; m(some(1))", "i64"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
}

func TestPatternCoverageAndScopes(t *testing.T) {
	for _, tc := range []struct{ source, message string }{
		{"match some(1) { Some(x) => x }", "non-exhaustive match"},
		{"let x: Option[Option[i64]] = none(); match x { Some(Some(v)) => v, None => 0 }", "non-exhaustive match"},
		{"match some(1) { _ => 0, Some(x) => x }", "unreachable or incompatible"},
		{"match some(1) { Some(x) => x, Some(y) => y, None => 0 }", "unreachable or incompatible"},
		{"match 1 { 1 => 1, 1.0 => 2, _ => 0 }", "unreachable or incompatible"},
		{"match 1 { 1 => 1 }", "non-exhaustive match"},
		{"match 1 { Some(x) => x, _ => 0 }", "unreachable or incompatible"},
		{"match some(1) { Some(x) => x, None => 0 }; x", "identifier not found"},
		{"match some(1) { Some(x) => { x = 2; }, None => 0 }", "immutable binding"},
		{"match some(\"s\") { Some(x) => x + 1, None => 0 }", "operator + is not defined"},
		{"match true { true => 1 }", "non-exhaustive match"},
	} {
		t.Run(tc.source, func(t *testing.T) { reject(t, tc.source, tc.message) })
	}
}
