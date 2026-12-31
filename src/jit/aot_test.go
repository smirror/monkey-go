package jit

import (
	"context"
	"fmt"
	"monkey-go/src/bytecode"
	"monkey-go/src/engine"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// Keep the external toolchain and its artifacts out of normal Monkey builds.
func TestAOT(t *testing.T) {
	if os.Getenv("MONKEY_TEST_AOT") != "1" {
		t.Skip("set MONKEY_TEST_AOT=1 with llc, opt and cc installed")
	}
	for _, tool := range []string{"llc", "opt", "cc"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Fatal(err)
		}
	}
	var totals routeTotals
	for _, tc := range contractCases {
		t.Run(tc.ID, func(t *testing.T) {
			run := executeContract(t, tc)
			if diff := firstMismatch(tc.Want, run.got); diff != "" {
				t.Errorf("%s: %s; want %+v; got %+v", tc.ID, diff, tc.Want, run.got)
				run.saveReproduction(t, diff)
			}
			for i, o := range run.got {
				totals[i].record(o, tc.Want)
			}
		})
	}
	totals.report(t)
}

type routeTotals [len(routes)]routeCount

func (totals routeTotals) report(t *testing.T) {
	complete := !t.Failed() && len(contractCases) >= 38
	t.Logf("cases=%d", len(contractCases))
	for i, c := range totals {
		observed := c.matched + c.mismatched
		t.Logf("%s: matched=%d mismatched=%d unavailable=%d observed=%d filtered=%d", routes[i], c.matched, c.mismatched, c.unavailable, observed, len(contractCases)-observed-c.unavailable)
		complete = complete && c.matched == len(contractCases)
	}
	// A filtered replay must not generate the full-suite CI marker.
	if complete {
		t.Logf("AOT contract complete: %d cases x %d paths = %d", len(contractCases), len(routes), len(contractCases)*len(routes))
	}
}

type routeCount struct{ matched, mismatched, unavailable int }

func (c *routeCount) record(got, want observation) {
	switch {
	case got.missing():
		c.unavailable++
	case got != want:
		c.mismatched++
	default:
		c.matched++
	}
}

type contractRun struct {
	tc      scalarCase
	dir     string
	program *bytecode.Program
	got     observations
}

func executeContract(t *testing.T, tc scalarCase) contractRun {
	t.Helper()
	ir, program, err := compileIR(engine.AnalyzeTypes("jit.mk", tc.Source))
	run := contractRun{tc: tc, dir: t.TempDir(), program: program}
	managed := observeManaged(tc.Source, program, "")
	copy(run.got[:], managed[:])
	if err == nil {
		err = os.WriteFile(filepath.Join(run.dir, "program.ll"), []byte(ir), 0600)
	}
	for i, v := range variants {
		if err != nil {
			run.got[i+len(managed)] = observation{Problem: err.Error()}
		} else {
			run.got[i+len(managed)] = runVariant(t.Context(), run.dir, program, v)
		}
	}
	return run
}

func TestUnsupportedLowering(t *testing.T) {
	// Shift is valid in the two Go engines but outside the native subset.
	tc := scalarCase{"shift", "1 << 2", observation{Kind: "i64", Value: "4"}}
	run := executeContract(t, tc)
	if diff := firstMismatch(tc.Want, run.got); diff != "llc-O0: no valid observation" {
		t.Fatalf("unexpected first mismatch %q: %+v", diff, run.got)
	}
	for _, o := range run.got[2:] {
		if o.Problem == "" {
			t.Errorf("missing rejection: %+v", o)
		}
	}
}

// Each command runs in a fresh case directory. Only opt writes optimized.ll;
// neither llc invocation on the original module can change its input.
type variant struct {
	name, level string
	optimize    bool
}

var variants = [...]variant{{"O0", "-O0", false}, {"O2", "-O2", false}, {"opt-O2", "-O2", true}}

func (v variant) commands() [][]string {
	var steps [][]string
	input := "program.ll"
	if v.optimize {
		input = "optimized.ll"
		steps = append(steps, []string{"opt", "-passes=default<O2>", "-S", "program.ll", "-o", input})
	}
	return append(steps,
		[]string{"llc", v.level, "-filetype=obj", "-relocation-model=pic", input, "-o", v.name + ".o"},
		[]string{"cc", v.name + ".o", "-o", v.name})
}

func runVariant(parent context.Context, dir string, program *bytecode.Program, v variant) observation {
	ctx, cancel := context.WithTimeout(parent, 10*time.Second)
	defer cancel()
	for _, args := range v.commands() {
		cmd := exec.CommandContext(ctx, args[0], args[1:]...)
		cmd.Dir = dir
		// A linker child may still hold the output pipes after cc is killed.
		cmd.WaitDelay = time.Second
		out, err := cmd.CombinedOutput()
		if ctx.Err() != nil {
			return observation{Problem: ctx.Err().Error()}
		}
		if err != nil {
			return observation{Problem: fmt.Sprintf("%v: %v: %s", args, err, out)}
		}
	}
	cmd := exec.CommandContext(ctx, filepath.Join(dir, v.name))
	cmd.WaitDelay = time.Second
	return nativeObservation(runNative(ctx, cmd, program))
}
