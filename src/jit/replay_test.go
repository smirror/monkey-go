package jit

import (
	"context"
	"encoding/json"
	"fmt"
	"monkey-go/src/bytecode"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Keep portable inputs, not native executables. PCs in the native fault
// protocol are indexes in program.Spans, not offsets in the LLVM module.
type reproduction struct {
	Case          scalarCase
	FirstMismatch string
	Observed      map[string]observation
	Commands      map[string][][]string
	Versions      map[string]string
	SourceMap     map[int]string
	Replay        string
}

func toolVersions(ctx context.Context) map[string]string {
	versions := map[string]string{"go": runtime.Version() + " " + runtime.GOOS + "/" + runtime.GOARCH}
	for _, tool := range []string{"opt", "llc", "cc"} {
		cmd := exec.CommandContext(ctx, tool, "--version")
		cmd.WaitDelay = time.Second
		out, err := cmd.CombinedOutput()
		if err != nil {
			versions[tool] = err.Error()
			continue
		}
		line, _, _ := strings.Cut(string(out), "\n")
		versions[tool] = cmd.Path + ": " + line
	}
	return versions
}

func sourceLocations(program *bytecode.Program) map[int]string {
	if program == nil {
		return nil
	}
	locations := make(map[int]string)
	for pc, span := range program.Spans {
		if span.Source != nil {
			locations[pc] = fmt.Sprintf("%s:%d:%d", span.Source.Name, span.Start.Line, span.Start.Column)
		}
	}
	return locations
}

func (run contractRun) saveReproduction(t *testing.T, diff string) {
	t.Helper()
	tc := run.tc
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	r := reproduction{
		Case: tc, FirstMismatch: diff, Versions: toolVersions(ctx),
		Observed: make(map[string]observation), Commands: make(map[string][][]string), SourceMap: sourceLocations(run.program),
		Replay: fmt.Sprintf("MONKEY_TEST_AOT=1 go test -count=1 -v -run '^TestAOT$/^%s$' ./src/jit", tc.ID),
	}
	for i, o := range run.got {
		r.Observed[routes[i]] = o
	}
	for i, v := range variants {
		r.Commands[routes[i+2]] = append(v.commands(), []string{"./" + v.name})
	}
	report, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("replay: %s", r.Replay)
	writeArtifact(t, "report.json", report)
	writeArtifact(t, "jit.mk", []byte(tc.Source))
	for _, name := range []string{"program.ll", "optimized.ll"} {
		data, err := os.ReadFile(filepath.Join(run.dir, name))
		if err != nil {
			t.Logf("%s unavailable: %v", name, err)
			continue
		}
		writeArtifact(t, name, data)
	}
}

func writeArtifact(t *testing.T, name string, data []byte) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(t.ArtifactDir(), name), data, 0600); err != nil {
		t.Error(err)
	}
}
