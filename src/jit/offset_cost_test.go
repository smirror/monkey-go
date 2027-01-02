//go:build darwin || linux

package jit

import (
	"context"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"

	"monkey-go/src/compiler"
	"monkey-go/src/engine"
	"monkey-go/src/vm"
)

// Report medians, not a CI performance threshold. A repeat here is a new
// process running the same final executable, not a call inside a warm JIT.
type offsetCosts struct {
	build, first, repeat, bytes, rss []int64
}

func medianCost(samples []int64) int64 {
	slices.Sort(samples)
	return samples[len(samples)/2]
}

func TestOffsetCosts(t *testing.T) {
	if os.Getenv("MONKEY_MEASURE_AOT") != "1" {
		t.Skip("set MONKEY_MEASURE_AOT=1 to measure native tools and process launches")
	}
	levels := []variant{variants[0], variants[2]}
	cost := make(map[string]*offsetCosts)
	for _, v := range levels {
		cost[v.name] = new(offsetCosts)
	}
	for round := range 5 {
		for _, v := range levels {
			cost[v.name].sample(t, v, round)
		}
		slices.Reverse(levels)
	}
	for _, v := range levels {
		c := cost[v.name]
		t.Logf("%s medians: build_ns=%d first_ns=%d repeat_ns=%d bytes=%d rss_bytes=%d", v.name,
			medianCost(c.build), medianCost(c.first), medianCost(c.repeat), medianCost(c.bytes), medianCost(c.rss))
	}
	reportBreakEven(t, cost["O0"], cost["opt-O2"])
}

func (c *offsetCosts) sample(t *testing.T, v variant, round int) {
	t.Helper()
	dir := t.TempDir()
	start := time.Now()
	program, reports := compiler.Compile(engine.AnalyzeTypes("sum.mk", offsetSum))
	if len(reports) != 0 {
		t.Fatal(reports)
	}
	ir, err := lowerProgram(program)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "program.ll"), []byte(ir), 0600); err != nil {
		t.Fatal(err)
	}
	path, err := buildCandidate(t.Context(), dir, v)
	if err != nil {
		t.Fatal(err)
	}
	build := time.Since(start).Nanoseconds()
	c.build = append(c.build, build)
	checkOffsetResult(t, engineObservationFromVM(vm.Run(program)))
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	c.bytes = append(c.bytes, info.Size())
	first, rss := timedOffset(t, path)
	c.first = append(c.first, first)
	c.rss = append(c.rss, rss)
	var repeat []int64
	for range 11 {
		ns, _ := timedOffset(t, path)
		repeat = append(repeat, ns)
	}
	c.repeat = append(c.repeat, repeat...)
	t.Logf("%s round=%d build_ns=%d first_ns=%d repeat_ns=%v bytes=%d first_rss_bytes=%d", v.name, round, build, first, repeat, info.Size(), rss)
}

func engineObservationFromVM(r vm.Result) observation {
	return engineObservation(r.Value, r.Diagnostics)
}

func checkOffsetResult(t *testing.T, got observation) {
	t.Helper()
	if got != (observation{Kind: "i64", Value: "5000050000"}) {
		t.Fatalf("VM: %+v", got)
	}
}

func timedOffset(t *testing.T, path string) (int64, int64) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path)
	start := time.Now()
	out, err := cmd.Output()
	ns := time.Since(start).Nanoseconds()
	if err != nil || string(out) != "i64:5000050000\n" {
		t.Fatalf("native: %q, %v", out, err)
	}
	rss := cmd.ProcessState.SysUsage().(*syscall.Rusage).Maxrss
	if runtime.GOOS == "linux" {
		rss *= 1024
	}
	return ns, int64(rss)
}

func reportBreakEven(t *testing.T, plain, opt *offsetCosts) {
	extra := medianCost(opt.build) - medianCost(plain.build)
	debt := extra + medianCost(opt.first) - medianCost(plain.first)
	saving := medianCost(plain.repeat) - medianCost(opt.repeat)
	switch {
	case debt <= 0:
		t.Log("optimization cost recovered on the first run")
	case saving <= 0:
		t.Log("no recovery at the measured median repeat cost")
	default:
		t.Logf("break-even launches incl first: %.0f", 1+math.Ceil(float64(debt)/float64(saving)))
	}
}
