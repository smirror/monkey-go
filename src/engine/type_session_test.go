package engine

import (
	"monkey-go/src/typecheck"
	"monkey-go/src/types"
	"strings"
	"testing"
)

func assertTypeSession(t *testing.T, s *TypeSession, source string, want *types.Type) *typecheck.Result {
	t.Helper()
	result := s.Analyze("session.mk", source)
	if len(result.Diagnostics) != 0 {
		t.Fatalf("analysis %q: diagnostics=%+v", source, result.Diagnostics)
	}
	if result.Next == nil {
		t.Fatalf("no accepted state for %q", source)
	}
	if !types.Equal(result.Type, want) {
		t.Fatalf("analysis %q: type=%v, want %v", source, result.Type, want)
	}
	return result
}

func rejectTypeSession(t *testing.T, s *TypeSession, source, message string) {
	t.Helper()
	result := s.Analyze("failed.mk", source)
	if result.Next != nil || len(result.Diagnostics) == 0 {
		t.Fatalf("accepted invalid submission: %q", source)
	}
	for _, d := range result.Diagnostics {
		if !strings.Contains(d.Message, message) {
			continue
		}
		if d.Span.Source == nil {
			t.Fatal("missing diagnostic source")
		}
		if d.Span.Source.Name != "failed.mk" {
			t.Fatalf("wrong diagnostic source: %q", d.Span.Source.Name)
		}
		return
	}
	t.Fatalf("want %q, got %+v", message, result.Diagnostics)
}

func TestTypeSessionCommitAndRollback(t *testing.T) {
	s := NewTypeSession()
	first := assertTypeSession(t, s, "let mut n: i64 = 1; let twice = macro(x) { x + x }; n", types.I64)
	assertTypeSession(t, s, "n = twice(n); n", types.I64)

	// Type errors must roll back both macro registration and type shadowing.
	rejectTypeSession(t, s, "let twice = macro(x) { \"wrong\" }; let n = \"shadow\"; let invalid: i64 = \"bad\";", "cannot assign")
	assertTypeSession(t, s, "n += twice(2); n", types.I64)

	// Expansion errors also discard a replacement macro.
	rejectTypeSession(t, s, "let twice = macro(x, y) { x + y }; twice(1)", "expects 2 arguments")
	assertTypeSession(t, s, "twice(n)", types.I64)

	rejectTypeSession(t, s, "let hidden = macro(x) { x }; missing", "identifier not found")
	rejectTypeSession(t, s, "hidden(1)", "identifier not found")
	rejectTypeSession(t, s, "let n = ;", "no prefix parse function")
	assertTypeSession(t, s, "n", types.I64)

	// Snapshots returned to hosts remain unchanged after later submissions.
	assertTypeSession(t, s, "let n = \"new\"; n", types.Text)
	if typ, ok := first.Next.Lookup("n"); !ok || !types.Equal(typ, types.I64) {
		t.Fatal("previous accepted type snapshot changed")
	}
}

func TestTypeSessionGenericStateAndNoEvaluation(t *testing.T) {
	var s TypeSession // zero value is usable
	assertTypeSession(t, &s, "let id = fn(x) { x }; let value: i64 = 1 / 0; print(value); value", types.I64)
	assertTypeSession(t, &s, "id(1)", types.I64)
	assertTypeSession(t, &s, "id(\"text\")", types.Text)
	rejectTypeSession(t, &s, "let invalid: i64 = id(\"text\");", "cannot assign")
	assertTypeSession(t, &s, "id(true)", types.Bool)

	// Each independent session has its own lexical and macro state.
	rejectTypeSession(t, NewTypeSession(), "id(1)", "identifier not found")
	rejectTypeSession(t, NewTypeSession(), "value", "identifier not found")
}

func TestConcurrentPreludeIsolation(t *testing.T) {
	for range 8 {
		t.Run("session", func(t *testing.T) {
			t.Parallel()
			s := NewTypeSession()
			rejectTypeSession(t, s, "privateValue", "identifier not found")
			assertTypeSession(t, s, "let privateValue=42; privateValue", types.I64)
			rejectTypeSession(t, NewTypeSession(), "privateValue", "identifier not found")
		})
	}
}
