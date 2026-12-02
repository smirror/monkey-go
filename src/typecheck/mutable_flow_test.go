package typecheck_test

import "testing"

func TestMutableLocalNarrowing(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"let f = fn() -> i64 { let mut x: i64 | None = 1; if (x != none()) { x + 1 } else { 0 } }; f()", "i64"},
		{"let f = fn(mut x: i64 | None) -> i64 { if (x == none()) { return 0; }; x + 1 }; f(1)", "i64"},
		{"let f = fn() -> i64 { let mut x: i64 | None = 1; if (x != none()) { x = none(); 0 } else { 0 } }; f()", "i64"},
		{"let f = fn() -> i64 { let mut x: i64 | None = 1; while x != none() { x + 1; x = none(); } 0 }; f()", "i64"},
		{"let f = fn() -> i64 { let mut x: i64 | None = 1; if (x != none()) { x += 1; 0 } else { 0 } }; f()", "i64"},
		{"let f = fn() -> Bool { let mut x: i64 | None = 1; x != none() && x > 0 }; f()", "Bool"},
		{"let f = fn() -> i64 { let mut x: i64 | None = 1; if (x == none()) { return 0; }; let y = 2; x + y }; f()", "i64"},
		{"let f = fn() -> i64 { let mut x: i64 | None = 1; if (x != none()) { x = none(); if (x != none()) { x + 1 } else { 0 } } else { 0 } }; f()", "i64"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
}

func TestMutableNarrowingInvalidation(t *testing.T) {
	for _, source := range []string{
		"let f = fn() { let mut x: i64 | None = 1; if (x != none()) { x = none(); x + 1 } else { 0 } }; f()",
		"let f = fn() { let mut x: i64 | None = 1; let clear = fn() { x = none() }; if (x != none()) { clear(); x + 1 } else { 0 } }; f()",
		"let f = fn() { let mut x: i64 | None = 1; if (x != none() && (x = none()) == none()) { x + 1 } else { 0 } }; f()",
		"let f = fn() { let mut x: i64 | None = 1; if (x == none()) { return 0; }; while true { x = none(); break; } x + 1 }; f()",
		"let f = fn() { let mut x: i64 | None = 1; if (x == none()) { return 0; }; {1: (x = none()), 2: x + 1} }; f()",
		"let f = fn() { let mut x: i64 | None = 1; if (x != none()) { x = if (true) { none() } else { 1 }; x + 1 } else { 0 } }; f()",
		"let f = fn() { let mut x: i64 | None = 1; if (x != none()) { if (true) { x = none(); }; x + 1 } else { 0 } }; f()",
		"let f = fn() { let mut x: i64 | None = 1; if (x == none()) { return 0; }; for i in [1,2] { x + 1; x = none(); } 0 }; f()",
		"let f = fn() { let mut x: i64 | None = 1; if (x == none()) { return 0; }; while x + 1 > 0 { x = none(); } 0 }; f()",
		"let f = fn() { let mut x: i64 | None = 1; if (x != none()) { let g = fn(lazy y: i64 | None) { y }; g(x); x + 1 } else { 0 } }; f()",
	} {
		t.Run(source, func(t *testing.T) { reject(t, source, "operator + is not defined") })
	}
}
