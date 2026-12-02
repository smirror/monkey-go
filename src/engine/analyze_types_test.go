package engine

import (
	"monkey-go/src/typecheck"
	"monkey-go/src/types"
	"testing"
)

func TestAnalyzeTypesDoesNotExecute(t *testing.T) {
	result := AnalyzeTypes("check.mk", "let x: i64 = 1 / 0; print(x); x")
	if len(result.Diagnostics) != 0 || !types.Equal(result.Type, types.I64) {
		t.Fatalf("unexpected analysis: %+v", result.Diagnostics)
	}
}

func TestAnalyzeTypesReportsSyntaxAndTypeErrors(t *testing.T) {
	for _, source := range []string{"let = 1", "let x: i64 = \"bad\"", "missing"} {
		result := AnalyzeTypes("check.mk", source)
		if len(result.Diagnostics) == 0 || result.Next != nil {
			t.Fatalf("accepted invalid source %q", source)
		}
	}
	result := AnalyzeTypes("check.mk", "let x: i64 = \"bad\"")
	if result.Diagnostics[0].Kind != typecheck.DiagnosticKind {
		t.Fatal("missing type diagnostic kind")
	}
}
