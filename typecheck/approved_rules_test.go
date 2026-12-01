package typecheck_test

import "testing"

func TestApprovedScalarRules(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"let x: f64 = 42; x", "f64"},
		{"let x: f64 = -42; x", "f64"},
		{"let x: f64 = 9007199254740992; x", "f64"},
		{"let a: Array[f64] = [1, -2, 3.0]; a", "Array[f64]"},
		{"let f = fn(x: f64) -> f64 { x }; f(2)", "f64"},
		{"let f = fn(lazy x: f64) -> f64 { x }; f(2)", "f64"},
		{"let f = fn() -> f64 { return 2; }; f()", "f64"},
		{"let x: f64 = if (true) { 1 } else { 2 }; x", "f64"},
		{"let mut x: f64 = 0.0; x = 1; x", "f64"},
		{"let x = 1; x + 2.0", "f64"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
	for _, tc := range []struct{ source, message string }{
		{"if (1) { 2 }", "cannot assign i64 to Bool"},
		{"if (none()) { 2 }", "cannot assign None to Bool"},
		{"while 1 { break; }", "cannot assign i64 to Bool"},
		{"!()", "cannot assign Unit to Bool"},
		{"true && 1", "cannot assign i64 to Bool"},
		{"1 || false", "cannot assign i64 to Bool"},
		{"let x: f64 = 9007199254740993; x", "not exactly representable"},
		{"let x = 1; let y: f64 = x; y", "cannot assign i64 to f64"},
		{"let x: f64 = 1 + 2; x", "cannot assign i64 to f64"},
	} {
		t.Run(tc.source, func(t *testing.T) { reject(t, tc.source, tc.message) })
	}
}

func TestUncapturedMutableNarrowing(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"let f = fn() -> i64 { let mut x: i64 | None = 1; if (x != none()) { x + 1 } else { 0 } }; f()", "i64"},
		{"let f = fn(mut x: i64 | None) -> i64 { if (x == none()) { return 0; }; x + 1 }; f(1)", "i64"},
		{"let f = fn() -> i64 { let mut x: i64 | None = 1; if (x != none()) { x = none(); 0 } else { 0 } }; f()", "i64"},
		{"let f = fn() -> i64 { let mut x: i64 | None = 1; while x != none() { x + 1; x = none(); } 0 }; f()", "i64"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
	for _, source := range []string{
		"let f = fn() { let mut x: i64 | None = 1; if (x != none()) { x = none(); x + 1 } else { 0 } }; f()",
		"let f = fn() { let mut x: i64 | None = 1; let clear = fn() { x = none() }; if (x != none()) { clear(); x + 1 } else { 0 } }; f()",
		"let f = fn() { let mut x: i64 | None = 1; if (x != none() && (x = none()) == none()) { x + 1 } else { 0 } }; f()",
		"let f = fn() { let mut x: i64 | None = 1; if (x == none()) { return 0; }; while true { x = none(); break; } x + 1 }; f()",
		"let f = fn() { let mut x: i64 | None = 1; if (x == none()) { return 0; }; {1: (x = none()), 2: x + 1} }; f()",
	} {
		t.Run(source, func(t *testing.T) { reject(t, source, "operator + is not defined") })
	}
}
