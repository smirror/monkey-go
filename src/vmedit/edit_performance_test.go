package vmedit

import (
	"encoding/json"
	"fmt"
	"monkey-go/src/engine"
	"os"
	"runtime"
	"slices"
	"strconv"
	"testing"
	"time"
)

type editWork struct {
	Loaded, Parsed, Checked, ReusedChecks, Compiled, ReusedCode int
	CompiledBodies, ReusedBodies                                int
	SourceBytes, CodeBytes                                      int
}

type editPerfRow struct {
	Iteration  int
	Mode, Edit string
	ElapsedNS  int64
	editWork
}

type perfStep struct {
	editStep
	want  editObservation
	full  editWork
	times map[string][]int64
}

// Run alone in a fresh process to measure the one-shot workload, including
// first use of the language prelude, independently of the warm edit loop.
func TestEditOneShot(t *testing.T) {
	step := editStep{"initial", editProject("none")}
	start := time.Now()
	r := runFullEdit(t, step.files)
	elapsed := time.Since(start)
	verifyPerfEdit(t, step.name, r, expectedEdit(step))
	t.Logf("one-shot full build: %dns", elapsed.Nanoseconds())
}

func TestEditPerformance(t *testing.T) {
	arg := os.Getenv("MONKEY_REUSE_SAMPLES")
	if arg == "" {
		t.Skip("set MONKEY_REUSE_SAMPLES to repeat the edit sequence")
	}
	n, err := strconv.Atoi(arg)
	if err != nil || n < 2 {
		t.Fatal("MONKEY_REUSE_SAMPLES must be >= 2")
	}
	previous := runtime.GOMAXPROCS(1)
	defer runtime.GOMAXPROCS(previous)
	steps := editSequence()
	if mode := os.Getenv("MONKEY_REUSE_RSS"); mode != "" {
		if os.Getenv("MONKEY_REUSE_FIRST") == "1" {
			steps = steps[:1]
		}
		editRSS(t, steps, mode, n)
		return
	}
	measureEditSeries(t, editBaseline(t, steps), n)
}

func measureEditSeries(t *testing.T, series []perfStep, n int) {
	modes := []string{"full", "incremental"}
	for i := range n {
		for _, mode := range modes {
			measureEditSequence(t, series, mode, i)
		}
		slices.Reverse(modes)
	}
	logEditTimes(t, series, modes)
}

func logEditTimes(t *testing.T, series []perfStep, modes []string) {
	for _, step := range series {
		for _, mode := range modes {
			ns := step.times[mode]
			n := len(ns)
			slices.Sort(ns)
			t.Logf("%s/%s p50=%dns p95=%dns", mode, step.name, ns[(n-1)/2], ns[(95*n-1)/100])
		}
	}
}

// Warm both paths and measure the uncached phase counts outside timed runs.
func editBaseline(t *testing.T, steps []editStep) []perfStep {
	var series []perfStep
	var s EditSession
	for _, step := range steps {
		want, full := runReferenceEdit(t, step.files)
		verifyPerfEdit(t, step.name, runFullEdit(t, step.files), want)
		series = append(series, perfStep{step, want, full, map[string][]int64{}})
		r := runPerfEdit(t, &s, "incremental", step)
		verifyPerfEdit(t, step.name, r, want)
	}
	return series
}

func measureEditSequence(t *testing.T, steps []perfStep, mode string, i int) {
	var s EditSession
	for _, step := range steps {
		start := time.Now()
		r := runPerfEdit(t, &s, mode, step.editStep)
		ns := time.Since(start).Nanoseconds()
		verifyPerfEdit(t, step.name, r, step.want)
		step.times[mode] = append(step.times[mode], ns)
		counts := step.full
		if mode == "incremental" {
			counts = perfWork(r.Stats)
		}
		emitPerfRow(t, editPerfRow{i, mode, step.name, ns, counts})
	}
}

func perfWork(stats EditStats) editWork {
	return editWork{
		Loaded: len(stats.Loaded), Parsed: len(stats.Parsed),
		Checked: len(stats.Checked), ReusedChecks: len(stats.ReusedChecks),
		Compiled: len(stats.Compiled), ReusedCode: len(stats.ReusedCode),
		CompiledBodies: stats.CompiledBodies, ReusedBodies: stats.ReusedBodies,
		SourceBytes: stats.SourceBytes, CodeBytes: stats.CodeBytes,
	}
}

func emitPerfRow(t *testing.T, row editPerfRow) {
	data, err := json.Marshal(row)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Printf("EDITPERF %s\n", data)
}

func verifyPerfEdit(t *testing.T, name string, r EditResult, want editObservation) {
	if got := observeEdit(r.Type, r.Value, r.Diagnostics); got != want {
		t.Fatalf("%s: got %+v, want %+v", name, got, want)
	}
	if want.Reports != "" && len(r.Stats.Compiled)+len(r.Stats.ReusedCode) != 0 {
		t.Fatalf("%s: compiled or reused code on rejection", name)
	}
}

func runPerfEdit(t *testing.T, s *EditSession, mode string, step editStep) EditResult {
	if mode == "incremental" {
		return s.Run(EditRequest{Entry: "main.mk", Files: step.files})
	}
	return runFullEdit(t, step.files)
}

func runFullEdit(t *testing.T, files map[string]string) EditResult {
	options := editOptions(files)
	text, failure := options.Source.ReadText(options.Entry)
	if failure != "" {
		t.Fatal(failure)
	}
	fresh := engine.NewTypeSessionWithModules(options)
	root := fresh.Analyze(options.Entry, text)
	r, _ := finishFullEdit(fresh, root)
	return r
}

// Run the compiled test binary under /usr/bin/time (-l Darwin, -v Linux)
// once per mode. Never warm or measure the other mode in this process.
func editRSS(t *testing.T, steps []editStep, mode string, n int) {
	if mode != "full" && mode != "incremental" {
		t.Fatal("MONKEY_REUSE_RSS must be full or incremental")
	}
	for range n {
		var s EditSession
		for _, step := range steps {
			r := runPerfEdit(t, &s, mode, step)
			verifyPerfEdit(t, step.name, r, expectedEdit(step))
		}
	}
}
