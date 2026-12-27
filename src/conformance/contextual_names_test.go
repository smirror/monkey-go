package conformance

import "testing"

func TestReservedWordsCannotNameBindings(t *testing.T) {
	for _, word := range []string{
		"fn", "macro", "let", "const", "true", "false", "if", "else", "return",
		"for", "in", "while", "break", "continue", "match",
	} {
		got := compareChecked(t, "let "+word+" = 42")
		if len(got.Diagnostics) == 0 || got.Diagnostics[0].Column != 5 {
			t.Errorf("expected a diagnostic at %q, got %+v", word, got)
		}
	}
}

// These names have a special meaning only in specific syntactic positions.
// Check the formatted program too: grouping and statement boundaries matter
// when distinguishing a call from a method or impl declaration.
func TestContextualNames(t *testing.T) {
	for _, name := range []string{
		"struct", "enum", "interface", "impl", "method", "alias", "type",
		"mut", "lazy", "dyn", "ident", "expr",
	} {
		checkContextualName(t, "binding/"+name, "let "+name+" = 42; "+name)
	}
}

func TestContextualCalls(t *testing.T) {
	for _, tc := range []struct{ name, source string }{
		{"method", `fn method<T>(x:T) { x }; method<i64>(42)`},
		{"impl", `fn impl<T>(x:T) { x }; impl<i64>(42)`},
		{"modifiers", `let f = fn(lazy, mut) { lazy + mut }; f(40, 2)`},
		{"mutable", `let mut mut = 40; mut += 2; mut`},
		{"type", `fn describe(type:i64) { type }; describe(42)`},
	} {
		checkContextualName(t, tc.name, tc.source)
	}
}

func checkContextualName(t *testing.T, name, source string) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		checkValue(t, source, "42")
		checkValue(t, formatted(t, "name.mk", source), "42")
	})
}
