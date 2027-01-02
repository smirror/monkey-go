package cli

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"monkey-go/src/internal/editimpact"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"sync"
	"time"
)

type shadowOptions struct {
	dir, inputs string
	force       bool
}

type testProfile struct {
	Engine, Compiler, Runtime, CPU, Optimization, Permissions string
}

type shadowState struct {
	Schema  string
	Profile testProfile
	Inputs  string
	Suites  map[string]shadowSuite
}

type shadowSuite struct {
	Graph  map[string]editimpact.Definition
	Passed map[string]bool
}

type shadowRun struct {
	shadowOptions
	before, after             shadowState
	out                       io.Writer
	start                     time.Time
	disabledAtStart           bool
	suite                     string
	selected                  map[string]bool
	entry                     string
	total, candidates, misses int
	err                       error
}

func fingerprint(values ...string) string {
	h := sha256.New()
	for _, value := range values {
		_, _ = fmt.Fprintf(h, "%d:%s", len(value), value) // hash.Hash writes never fail.
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

// The compiler and Monkey runtime ship in the same executable, including
// local builds without a version tag. Hash it once per process.
var binaryVersion = sync.OnceValues(func() (string, error) {
	path, err := os.Executable()
	if err != nil {
		return "", err
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	_, err = io.Copy(h, f)
	return fmt.Sprintf("%x", h.Sum(nil)), errors.Join(err, f.Close())
})

func (g runFlags) profile() (testProfile, error) {
	version, err := binaryVersion()
	if err != nil {
		return testProfile{}, err
	}
	cwd, err := os.Getwd()
	if err != nil {
		return testProfile{}, err
	}
	return testProfile{
		Engine:       g.backend,
		Compiler:     version,
		Runtime:      runtime.Version() + ":" + version,
		CPU:          targetCPU(version),
		Optimization: "default",
		Permissions:  fingerprint(cwd, g.moduleRoot, g.fileRoot, fmt.Sprint(g.write)),
	}, nil
}

// Read the binary's actual target, not the current shell's build flags.
// If the toolchain does not expose tuning, scope the fallback to this build.
func targetCPU(version string) string {
	platform := runtime.GOOS + "/" + runtime.GOARCH
	key := "GO" + strings.ToUpper(strings.TrimSuffix(runtime.GOARCH, "le"))
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, setting := range info.Settings {
			if setting.Key == key {
				return platform + "/" + key + "=" + setting.Value
			}
		}
	}
	return platform + "/build=" + version
}

const shadowSchema = "monkey.test.shadow/v1"
const baseline = "shadow-v1.json"
const reproducer = "miss-v1.json"

func startShadow(g runFlags, out io.Writer) (*shadowRun, error) {
	r := &shadowRun{shadowOptions: g.shadowOptions, out: out, start: time.Now()}
	profile, err := g.profile()
	if err != nil {
		return nil, err
	}
	r.after = shadowState{Schema: shadowSchema, Profile: profile, Inputs: fingerprint(g.inputs), Suites: map[string]shadowSuite{}}
	if err = os.MkdirAll(g.dir, 0700); err != nil {
		return nil, err
	}
	_, err = os.Lstat(filepath.Join(g.dir, reproducer))
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	r.disabledAtStart = err == nil
	return r, r.consume()
}

// Consume the last completed run before executing anything. An interruption
// leaves no passes to propose on the next invocation.
func (r *shadowRun) consume() error {
	path := filepath.Join(r.dir, baseline)
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return errors.New("expected regular shadow baseline")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err = json.Unmarshal(data, &r.before); err != nil {
		return err
	}
	if r.before.Schema != shadowSchema || r.before.Suites == nil {
		return errors.New("not a Monkey shadow baseline")
	}
	return os.Remove(path)
}

func (r *shadowRun) save(name string, value any) (err error) {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(r.dir, ".shadow-*")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.Remove(f.Name())) }()
	_, err = f.Write(data)
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	// Publish atomically without replacing a file created since consume.
	return os.Link(f.Name(), filepath.Join(r.dir, name))
}

func (r *shadowRun) log(format string, args ...any) {
	if _, err := fmt.Fprintf(r.out, format, args...); err != nil && r.err == nil {
		r.err = err
	}
}

func (r *shadowRun) finish() error {
	r.log("shadow candidates=%d full=%d reduction=%d misses=%d full_wall=%s\n", r.candidates, r.total, r.total-r.candidates, r.misses, time.Since(r.start))
	if r.err != nil {
		return r.err
	}
	if r.disabledAtStart || r.misses != 0 {
		return nil
	}
	return r.save(baseline, r.after)
}

type shadowMiss struct {
	Suite, Test   string
	Before, After shadowState
}

func (r *shadowRun) observe(name string, passed bool) {
	key := fingerprint(r.entry, name)
	r.after.Suites[r.suite].Passed[key] = passed
	if passed || r.selected[name] {
		return
	}
	r.misses++
	r.log("shadow miss %s; reuse disabled\n", name)
	// Persist the first counterexample immediately, but keep the proposal
	// frozen for every remaining suite in this invocation.
	if r.misses == 1 {
		r.err = errors.Join(r.err, r.save(reproducer, shadowMiss{r.suite, key, r.before, r.after}))
	}
}
