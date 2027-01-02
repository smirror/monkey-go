package jit

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"monkey-go/src/bytecode"
	"monkey-go/src/engine"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// The distribution unit is a single closed program, not a compiler with a
// replaceable entry point. Build each fixture once per level and retain the
// evidence, never a native executable, as the CI artifact.
type finalCheck struct {
	Case                   scalarCase
	Level                  string
	Commands               [][]string
	SourceMap              map[int]string
	SHA256                 string
	Interpreter, VM, Final observation
}

type distribution struct {
	Tools    map[string]string
	Checks   []finalCheck
	Eligible bool
}

func TestDistributionCandidates(t *testing.T) {
	if os.Getenv("MONKEY_TEST_CANDIDATES") != "1" {
		t.Skip("set MONKEY_TEST_CANDIDATES=1 with LLVM, cc and strip installed")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Minute)
	defer cancel()
	d := distribution{Tools: distributionTools(t, ctx)}
	for _, tc := range contractCases {
		d.Checks = append(d.Checks, checkDistribution(t, ctx, tc)...)
	}
	err := d.validate(contractCases)
	d.Eligible = err == nil
	d.record(t)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Distribution candidates complete: %d programs, %d final images", len(contractCases), len(d.Checks))
}

func distributionTools(t *testing.T, ctx context.Context) map[string]string {
	t.Helper()
	tools := map[string]string{"go": runtime.Version() + " " + runtime.GOOS + "/" + runtime.GOARCH}
	for _, tool := range []string{"opt", "llc", "cc", "llvm-strip"} {
		out, err := exec.CommandContext(ctx, tool, "--version").CombinedOutput()
		if err != nil {
			t.Fatalf("%s version: %v: %s", tool, err, out)
		}
		first, rest, _ := strings.Cut(strings.TrimSpace(string(out)), "\n")
		if tool == "llvm-strip" && strings.Contains(rest, "LLVM version") {
			first, _, _ = strings.Cut(rest, "\n")
		}
		tools[tool] = first
	}
	return tools
}

func (d distribution) record(t *testing.T) {
	t.Helper()
	dir := os.Getenv("MONKEY_CANDIDATE_DIR")
	if dir == "" {
		dir = t.ArtifactDir()
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(filepath.Join(dir, "distribution.json"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	err = json.NewEncoder(f).Encode(d)
	if closeErr := f.Close(); closeErr != nil {
		t.Fatal(closeErr)
	}
	if err != nil {
		t.Fatal(err)
	}
}

func checkDistribution(t *testing.T, ctx context.Context, tc scalarCase) []finalCheck {
	t.Helper()
	ir, program, err := compileIR(engine.AnalyzeTypes("jit.mk", tc.Source))
	if err != nil {
		t.Fatalf("%s: %v", tc.ID, err)
	}
	managed := observeManaged(tc.Source, program, "")
	var checks []finalCheck
	for _, v := range []variant{variants[0], variants[2]} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "program.ll"), []byte(ir), 0600); err != nil {
			t.Fatal(err)
		}
		c := finalCheck{Case: tc, Level: v.name, Commands: finalCommands(v), SourceMap: sourceLocations(program), Interpreter: managed[0], VM: managed[1]}
		path, err := buildCandidate(ctx, dir, v)
		if err != nil {
			c.Final.Problem = err.Error()
		} else {
			c.SHA256, c.Final = observeImage(ctx, path, program)
		}
		checks = append(checks, c)
	}
	return checks
}

func finalCommands(v variant) [][]string {
	return append(v.commands(), []string{"llvm-strip", "-S", v.name})
}

func buildCandidate(parent context.Context, dir string, v variant) (string, error) {
	ctx, cancel := context.WithTimeout(parent, 15*time.Second)
	defer cancel()
	for _, args := range finalCommands(v) {
		cmd := exec.CommandContext(ctx, args[0], args[1:]...)
		cmd.Dir = dir
		cmd.WaitDelay = time.Second
		if out, err := cmd.CombinedOutput(); err != nil {
			return "", fmt.Errorf("%v: %w: %s", args, err, out)
		}
	}
	return filepath.Join(dir, v.name), nil
}

func imageHash(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", sha256.Sum256(data)), nil
}

func observeImage(parent context.Context, path string, p *bytecode.Program) (string, observation) {
	before, err := imageHash(path)
	if err != nil {
		return "", observation{Problem: err.Error()}
	}
	ctx, cancel := context.WithTimeout(parent, 10*time.Second)
	defer cancel()
	got := nativeObservation(runNative(ctx, exec.CommandContext(ctx, path), p))
	after, err := imageHash(path)
	if err != nil || after != before {
		return "", observation{Problem: "image changed while testing"}
	}
	return before, got
}
