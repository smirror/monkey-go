package typecheck_test

import "testing"

func TestLiteralMatchCoverage(t *testing.T) {
	for _, source := range []string{
		"match true { true => 1, false => 0 }",
		"match () { () => 1 }",
		"let x: Option[Bool] = some(true); match x { Some(true) => 1, Some(false) => 2, None => 0 }",
		"match 1 { 1.0 => 1, _ => 0 }",
		"match -1.5 { -1.5 => 1, _ => 0 }",
		"match \"a\" { \"a\" => 1, _ => 0 }",
		"let x: i64 | String = 1; match x { 1 => 1, \"a\" => 2, _ => 0 }",
		"let x: Option[i64] = some(2); match x { Some(1) => 1, Some(v) => v, None => 0 }",
	} {
		t.Run(source, func(t *testing.T) { checkType(t, source, "i64") })
	}
}

func TestLiteralMatchRejections(t *testing.T) {
	for _, tc := range []struct{ source, message string }{
		{"match true { true => 1 }", "non-exhaustive"},
		{"match 1 { 1 => 1 }", "non-exhaustive"},
		{"match \"a\" { \"a\" => 1 }", "non-exhaustive"},
		{"match 1 { 1 => 1, 1.0 => 2, _ => 0 }", "unreachable or incompatible"},
		{"match 1.0 { 1 => 1, 1.0 => 2, _ => 0 }", "unreachable or incompatible"},
		{"match 1 { 1.5 => 1, _ => 0 }", "unreachable or incompatible"},
		{"match 1.0 { 9007199254740993 => 1, _ => 0 }", "unreachable or incompatible"},
		{"match 1 { \"a\" => 1, _ => 0 }", "unreachable or incompatible"},
		{"match true { true => 1, false => 2, _ => 0 }", "unreachable or incompatible"},
		{"match () { () => 1, () => 2 }", "unreachable or incompatible"},
		{"let x: Option[Bool] = some(true); match x { Some(true) => 1, None => 0 }", "non-exhaustive"},
		{"match some(1) { Some(1) => 1, Some(1.0) => 2, _ => 0 }", "unreachable or incompatible"},
		{"match 0.0 { -0.0 => 1, 0 => 2, _ => 0 }", "unreachable or incompatible"},
	} {
		t.Run(tc.source, func(t *testing.T) { reject(t, tc.source, tc.message) })
	}
}
