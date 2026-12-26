package engine

import (
	"strings"
	"testing"
)

func TestAnalyzeModuleUsesExportRules(t *testing.T) {
	files := snapshotSources{
		"app/lib.mk": `let helper=import("../helper.mk");struct S{n:i64};{"S":S,"v":helper.v}`,
		"helper.mk":  `{"v":42}`,
	}
	s := NewTypeSessionWithModules(ModuleOptions{Source: files})
	first := s.AnalyzeModule("app/lib.mk")
	if len(first.Diagnostics) != 0 || len(s.CheckedModules()) != 2 {
		t.Fatal(first.Diagnostics)
	}
	files["app/lib.mk"] = "bad"
	if s.AnalyzeModule("app/./lib.mk") != first {
		t.Fatal("reloaded successful snapshot")
	}
	execute := s.Analyze("main.mk", `let lib=import("app/lib.mk");lib.S{n:lib.v}.n`)
	if len(execute.Diagnostics) != 0 {
		t.Fatal(execute.Diagnostics)
	}
}

func TestAnalyzeModuleStagesFailures(t *testing.T) {
	files := snapshotSources{"lib.mk": `let a=import("base.mk");{"v":bad}`, "base.mk": `{}`}
	s := NewTypeSessionWithModules(ModuleOptions{Source: files})
	result := s.AnalyzeModule("lib.mk")
	if len(result.Diagnostics) == 0 || len(s.CheckedModules()) != 0 {
		t.Fatal(result.Diagnostics)
	}
	first := result.Diagnostics[0]
	if first.Span.Source.Name != "lib.mk" || len(first.Stack) != 0 {
		t.Fatal(first)
	}
	files["lib.mk"] = `{"v":42}`
	if err := s.AnalyzeModule("lib.mk").Diagnostics; len(err) != 0 {
		t.Fatal(err)
	}
	if got := s.AnalyzeModule("../lib.mk").Diagnostics; len(got) != 1 || !strings.Contains(got[0].Message, "invalid module path") {
		t.Fatal(got)
	}
}

func TestAnalyzeModuleNoGrant(t *testing.T) {
	var s TypeSession
	if reports := s.AnalyzeModule("no.mk").Diagnostics; len(reports) == 0 {
		t.Fatal("read without grant")
	}
	if reports := s.AnalyzeModule("std:seq").Diagnostics; len(reports) > 0 {
		t.Fatal(reports)
	}
}
