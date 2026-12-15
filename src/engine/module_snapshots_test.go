package engine

import (
	"testing"

	"monkey-go/src/fileio"
	"monkey-go/src/types"
)

type snapshotSources map[string]string

func (s snapshotSources) ReadText(path string) (string, fileio.Failure) {
	if source, ok := s[path]; ok {
		return source, ""
	}
	return "", fileio.NotFound
}

func TestSnapshotsFollowDependencyOrderAndSurviveReconciliation(t *testing.T) {
	var empty TypeSession
	if len(empty.CheckedModules()) != 0 {
		t.Fatal("unexpected initial snapshots")
	}
	s := NewTypeSessionWithModules(ModuleOptions{Source: snapshotSources{
		"base.mk":  `{"x":40}`,
		"outer.mk": `let base=import("base.mk");{"x":base.x+2}`,
	}})
	result := s.Analyze("entry.mk", `let m=import("outer.mk");m.x`)
	if len(result.Diagnostics) != 0 {
		t.Fatal(result.Diagnostics)
	}
	before := s.CheckedModules()
	if len(before) != 2 {
		t.Fatal(before)
	}
	if len(before[0].Checked.Analysis.Program.Statements) != 1 || len(before[1].Checked.Analysis.Program.Statements) != 2 {
		t.Fatal("dependency must precede its importer")
	}
	ready := map[types.ID]bool{before[0].Layout.ID(): true}
	if err := s.ReconcileExecutedModules(nil, ready); err != nil {
		t.Fatal(err)
	}
	after := s.CheckedModules()
	if len(after) != 2 {
		t.Fatal("lost checked sources after partial execution")
	}
	for i, snap := range after {
		if snap != before[i] {
			t.Fatal("changed checked identity", i)
		}
	}
}
