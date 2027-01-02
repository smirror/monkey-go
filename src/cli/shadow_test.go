package cli

import (
	"debug/buildinfo"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func shadowCheck(t *testing.T, dir, path string, status int, want string, flags ...string) string {
	t.Helper()
	args := append([]string{"test", "--shadow", dir}, flags...)
	code, out, log := invoke(append(args, path), "")
	if code != status || !strings.Contains(log, want) {
		t.Fatalf("want status %d and %q: got %d\n%s%s", status, want, code, out, log)
	}
	return log
}

func TestShadowEditSequence(t *testing.T) {
	dir, root := t.TempDir(), t.TempDir()
	const source = `import leaf as l
fn helper(){l.value()>0}
fn test_body(){helper()}
fn test_stable(){true}
fn loaded(){read_file("data")==ok("A") || read_file("data")==ok("B")}
fn test_input(){loaded()}`
	path := putModule(t, root, "case_test.mk", source)
	leaf := func(n int) { putModule(t, root, "leaf.mk", fmt.Sprintf("fn value()->i64{%d}\n{\"value\":value}", n)) }
	leaf(1)
	putModule(t, root, "data", "A")
	var elapsed time.Duration
	var selected, total int
	run := func(label, backend string, n, count int, reason string) {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(root, "data"))
		if err != nil {
			t.Fatal(err)
		}
		start := time.Now()
		want := fmt.Sprintf("candidates=%d full=%d reduction=%d misses=0", n, count, count-n)
		log := shadowCheck(t, dir, path, ExitOK, want, "--module-root", root, "--fs-root", root,
			"--fixed-input-digest", fingerprint(string(data)), "--engine", backend)
		elapsed += time.Since(start)
		selected += n
		total += count
		if !strings.Contains(log, reason) {
			t.Fatal(log)
		}
		t.Log(label, log)
	}
	run("cold", "interp", 3, 3, "no completed baseline")
	leaf(2)
	run("body only", "interp", 1, 3, "select test_body: dependency implementation changed")
	putModule(t, root, "case_test.mk", source+"\nfn test_new(){true}")
	run("added", "interp", 1, 4, "select test_new: added")
	putModule(t, root, "case_test.mk", source)
	run("removed", "interp", 0, 3, "omit test_body")
	putModule(t, root, "data", "B")
	run("file only", "interp", 1, 3, "select test_input: fixed inputs changed")
	run("VM", "vm", 3, 3, "profile changed")
	run("back", "interp", 3, 3, "profile changed")
	t.Logf("sequence: candidates=%d full=%d reduction=%d misses=0 full invocation wall=%s", selected, total, total-selected, elapsed)
}

func TestShadowMiss(t *testing.T) {
	dir, root := t.TempDir(), t.TempDir()
	path := putModule(t, root, "private_test.mk", `fn test_private(){read_file("private")==ok("sensitive")}`)
	putModule(t, root, "private", "sensitive")
	flags := []string{"--fs-root", root, "--fixed-input-digest", "private-digest"}
	shadowCheck(t, dir, path, ExitOK, "candidates=1", flags...)
	checkRedacted(t, dir, baseline, root)
	// Deliberately break the fixed-input assertion. The real invocation must fail.
	putModule(t, root, "private", "changed")
	shadowCheck(t, dir, path, ExitFailure, "candidates=0 full=1 reduction=1 misses=1", flags...)
	data := checkRedacted(t, dir, reproducer, root)
	var miss shadowMiss
	if err := json.Unmarshal(data, &miss); err != nil {
		t.Fatal(err)
	}
	if !miss.Before.Suites[miss.Suite].Passed[miss.Test] || miss.After.Suites[miss.Suite].Passed[miss.Test] {
		t.Fatal("missing pass-to-failure evidence")
	}
	replay := shadowRun{shadowOptions: shadowOptions{dir: t.TempDir()}}
	if err := replay.save(baseline, miss.Before); err != nil {
		t.Fatal(err)
	}
	shadowCheck(t, replay.dir, path, ExitFailure, "misses=1", flags...)
	putModule(t, root, "private", "sensitive")
	shadowCheck(t, dir, path, ExitOK, "reuse disabled", flags...)
}

func checkRedacted(t *testing.T, dir, name, root string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"private", "sensitive", root, "changed"} {
		if strings.Contains(string(data), text) {
			t.Fatal("unredacted artifact")
		}
	}
	return data
}

func TestShadowConservative(t *testing.T) {
	dir, root := t.TempDir(), t.TempDir()
	write := func(src string) string { return putModule(t, root, "case_test.mk", src) }
	path := write(`fn test_a(){false}
fn test_b(){true}`)
	shadowCheck(t, dir, path, ExitFailure, "candidates=2")
	shadowCheck(t, dir, path, ExitFailure, "select test_a: no previous pass")
	shadowCheck(t, dir, path, ExitFailure, "select test_b: forced", "--force-all")
	if _, err := startShadow(runFlags{shadowOptions: shadowOptions{dir: dir}}, io.Discard); err != nil {
		t.Fatal(err)
	}
	shadowCheck(t, dir, path, ExitFailure, "no completed baseline")
	write(`fn test_a(){read_file("data")==ok("ok")}`)
	putModule(t, root, "data", "ok")
	shadowCheck(t, dir, path, ExitOK, "profile changed", "--fs-root", root)
	shadowCheck(t, dir, path, ExitOK, "uncontrolled file-read", "--fs-root", root)
	write(`let identity=macro(x){x};fn test_a(){identity(true)}`)
	shadowCheck(t, dir, path, ExitOK, "profile changed")
	shadowCheck(t, dir, path, ExitOK, "unknown or unresolved dependency")
}

func TestShadowUnknownEffect(t *testing.T) {
	dir, root := t.TempDir(), t.TempDir()
	path := putModule(t, root, "case_test.mk", `fn test_dynamic(){(fn(x:i64){x},0)[0](42)==42}
fn test_stable(){true}`)
	shadowCheck(t, dir, path, ExitOK, "candidates=2")
	log := shadowCheck(t, dir, path, ExitOK, "select test_dynamic: uncontrolled unknown")
	if !strings.Contains(log, "omit test_stable") {
		t.Fatal(log)
	}
}

func TestShadowInit(t *testing.T) {
	dir, root := t.TempDir(), t.TempDir()
	const source = "fn seed(){%d}\nseed()\nfn test_a(){true}"
	for i, want := range []string{"no completed baseline", "initializer: dependency implementation changed"} {
		path := putModule(t, root, "case_test.mk", fmt.Sprintf(source, i))
		shadowCheck(t, dir, path, ExitOK, want)
	}
}

func TestShadowProfileBoundaries(t *testing.T) {
	dir, root := t.TempDir(), t.TempDir()
	path := putModule(t, root, "case_test.mk", `fn test_a(){true}`)
	shadowCheck(t, dir, path, ExitOK, "no completed baseline")
	for _, change := range []func(*testProfile){
		func(p *testProfile) { p.Engine = "aot" }, func(p *testProfile) { p.Compiler = "other" },
		func(p *testProfile) { p.Runtime = "other" }, func(p *testProfile) { p.CPU = "other" },
		func(p *testProfile) { p.Optimization = "other" }, func(p *testProfile) { p.Permissions = "other" },
	} {
		r, err := startShadow(runFlags{shadowOptions: shadowOptions{dir: dir}}, io.Discard)
		if err != nil {
			t.Fatal(err)
		}
		change(&r.before.Profile)
		if err := r.save(baseline, r.before); err != nil {
			t.Fatal(err)
		}
		shadowCheck(t, dir, path, ExitOK, "select test_a: profile changed")
	}
}

func TestShadowFullRunner(t *testing.T) {
	dir, root := t.TempDir(), t.TempDir()
	putModule(t, root, "a_test.mk", `fn test_same(){false}`)
	putModule(t, root, "b_test.mk", `fn test_same(){true}`)
	putModule(t, root, "c_test.mk", "// expect-error runtime division by zero\n1 / 0")
	shadowCheck(t, dir, root, ExitFailure, "candidates=3 full=3")
	shadowCheck(t, dir, root, ExitFailure, "candidates=2 full=3 reduction=1 misses=0")
	shadowCheck(t, dir, "../engine/stdlib", ExitOK, "misses=0")
}

func TestShadowConcurrentMisses(t *testing.T) {
	for _, layout := range []string{"one file", "two files"} {
		t.Run(layout, func(t *testing.T) {
			dir, root := t.TempDir(), t.TempDir()
			const first = `fn test_a(){read_file("data")==ok("initial")}`
			const second = `fn test_b(){read_file("data")==ok("initial")}`
			if layout == "one file" {
				putModule(t, root, "a_test.mk", first+"\n"+second)
			} else {
				putModule(t, root, "a_test.mk", first)
				putModule(t, root, "b_test.mk", second)
			}
			flags := []string{"--fs-root", root, "--fixed-input-digest", "unchanged"}
			putModule(t, root, "data", "initial")
			shadowCheck(t, dir, root, ExitOK, "candidates=2 full=2", flags...)
			putModule(t, root, "data", "edited")
			log := shadowCheck(t, dir, root, ExitFailure, "candidates=0 full=2 reduction=2 misses=2", flags...)
			if strings.Count(log, "shadow miss ") != 2 {
				t.Fatal(log)
			}
			shadowCheck(t, dir, root, ExitFailure, "candidates=2 full=2 reduction=0 misses=0", flags...)
		})
	}
}

func TestShadowUnrelatedBaseline(t *testing.T) {
	dir := t.TempDir()
	path := putModule(t, t.TempDir(), "a_test.mk", `fn test_a(){true}`)
	const unrelated = `{"Schema":"other/v1","Suites":{},"data":"keep"}`
	file := putModule(t, dir, baseline, unrelated)
	shadowCheck(t, dir, path, ExitFailure, "not a Monkey shadow baseline")
	assertSource(t, file, unrelated)
	r := shadowRun{shadowOptions: shadowOptions{dir: dir}}
	if err := r.save(baseline, shadowState{}); !errors.Is(err, os.ErrExist) {
		t.Fatalf("save over existing file: %v", err)
	}
	assertSource(t, file, unrelated)
}

func TestShadowActualTarget(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	info, err := buildinfo.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	profile, err := (runFlags{backend: "vm"}).profile()
	if err != nil {
		t.Fatal(err)
	}
	tuning := "build=" + profile.Compiler
	for _, s := range info.Settings {
		switch s.Key {
		case "GO386", "GOAMD64", "GOARM", "GOARM64", "GOMIPS", "GOMIPS64", "GOPPC64", "GORISCV64", "GOWASM":
			tuning = s.Key + "=" + s.Value
		}
	}
	want := runtime.GOOS + "/" + runtime.GOARCH + "/" + tuning
	if profile.CPU != want {
		t.Fatalf("target %q, want %q", profile.CPU, want)
	}
	t.Logf("target: %s", profile.CPU)
}
