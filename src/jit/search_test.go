package jit

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"monkey-go/src/compiler"
	"monkey-go/src/engine"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"testing"
	"time"
)

type searchSettings struct {
	Seed           int64
	Cases          int64
	Generator      string
	Depth          int
	AOT            bool
	DiscardProduct bool
}

func (s searchSettings) paths() []string {
	if s.AOT {
		return routes[:]
	}
	return routes[:2]
}

func (s searchSettings) observe(t *testing.T, tc scalarCase) ([]observation, error) {
	source := tc.Source
	checked := engine.AnalyzeTypes("jit.mk", source)
	if len(checked.Diagnostics) != 0 || checked.Next == nil {
		return nil, fmt.Errorf("rejected: %v", checked.Diagnostics)
	}
	if s.AOT {
		return s.observeAOT(t, tc)
	}
	if s.DiscardProduct {
		checked = engine.AnalyzeTypes("jit.mk", discardProduct(checked, source))
	}
	program, reports := compiler.Compile(checked)
	if len(reports) != 0 {
		return nil, fmt.Errorf("compile: %v", reports)
	}
	managed := observeManaged(source, program, "")
	return managed[:], nil
}

func (s searchSettings) observeAOT(t *testing.T, tc scalarCase) ([]observation, error) {
	if s.DiscardProduct {
		return nil, fmt.Errorf("discard injection only supports managed paths")
	}
	run := executeContract(t, tc)
	// Release native outputs per trial rather than retaining a whole search.
	if err := os.RemoveAll(run.dir); err != nil {
		return nil, err
	}
	return run.got[:], nil
}

// Keep the kind on each path and the complete partition of equal outcomes.
// Values and fault positions may move, but which paths differ may not.
func disagreement(got []observation) (string, error) {
	var signature string
	different := false
	for i, o := range got {
		if o.missing() {
			return "", fmt.Errorf("%s unavailable: %+v", routes[i], o)
		}
		group := slices.Index(got, o)
		signature += fmt.Sprintf("%s:%s/%d;", routes[i], o.Kind, group)
		different = different || group != 0
	}
	if !different {
		return "", nil
	}
	return signature, nil
}

func (s searchSettings) compare(t *testing.T, tc scalarCase) (string, error) {
	got, err := s.observe(t, tc)
	if err != nil {
		return "", err
	}
	return disagreement(got)
}

type searchFailure struct {
	Settings                        searchSettings
	Paths                           []string
	Original                        string
	Signature                       string
	OriginalResults, ReducedResults []observation
	Versions                        map[string]string
}

func (m searchFailure) reduce(t *testing.T) string {
	return reduceSource(m.Original, func(candidate string) bool {
		diff, err := m.Settings.compare(t, scalarCase{Source: candidate})
		return err == nil && diff == m.Signature
	})
}

func (s searchSettings) versions(t *testing.T) map[string]string {
	if !s.AOT {
		return map[string]string{"go": runtime.Version() + " " + runtime.GOOS + "/" + runtime.GOARCH}
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	return toolVersions(ctx)
}

func (m searchFailure) save(t *testing.T, dir, reduced string) {
	m.Paths = m.Settings.paths()
	m.Versions = m.Settings.versions(t)
	m.OriginalResults = m.confirm(t, m.Original)
	m.ReducedResults = m.confirm(t, reduced)
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string][]byte{"manifest.json": data, "reduced.mk": []byte(reduced)} {
		if err := os.WriteFile(filepath.Join(dir, name), body, 0600); err != nil {
			t.Fatal(err)
		}
	}
}

func (m searchFailure) confirm(t *testing.T, source string) []observation {
	got, err := m.Settings.observe(t, scalarCase{Source: source})
	if err != nil {
		t.Fatal(err)
	}
	diff, err := disagreement(got)
	if err != nil {
		t.Fatal(err)
	}
	if diff == "" || diff != m.Signature {
		t.Fatalf("wanted %q, got %q: %+v", m.Signature, diff, got)
	}
	return got
}

func replaySearch(t *testing.T, dir string) {
	var m searchFailure
	data, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(m.Paths, m.Settings.paths()) {
		t.Fatalf("unsupported paths: %v", m.Paths)
	}
	source, err := os.ReadFile(filepath.Join(dir, "reduced.mk"))
	if err != nil {
		t.Fatal(err)
	}
	if err := m.reproduce(t, string(source)); err != nil {
		t.Fatal(err)
	}
	t.Logf("reproduced %s", m.Signature)
}

// Shrinking may move a fault. Replaying the saved program must not.
func (m searchFailure) reproduce(t *testing.T, source string) error {
	got := m.confirm(t, source)
	if !slices.Equal(got, m.ReducedResults) {
		return fmt.Errorf("replay changed: got %+v, recorded %+v", got, m.ReducedResults)
	}
	return nil
}

func TestTypedReplay(t *testing.T) {
	dir := os.Getenv("MONKEY_SEARCH_REPLAY")
	if dir == "" {
		t.Skip("set MONKEY_SEARCH_REPLAY to a trusted search artifact directory")
	}
	replaySearch(t, dir)
}

func searchInt(t *testing.T, key string, fallback int64) int64 {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		t.Fatalf("%s: %v", key, err)
	}
	return n
}

func TestTypedSearch(t *testing.T) {
	s := searchSettings{
		Seed: searchInt(t, "MONKEY_SEARCH_SEED", 661), Cases: searchInt(t, "MONKEY_SEARCH_CASES", 64),
		Generator: generatorVersion, Depth: searchDepth, AOT: os.Getenv("MONKEY_SEARCH_AOT") == "1",
	}
	if s.Cases < 0 {
		t.Fatal("negative case count")
	}
	start := time.Now()
	fixed := fixedSources()
	if len(fixed) != 6 {
		t.Fatalf("incomplete #560 corpus: %v", fixed)
	}
	for _, source := range fixed {
		s.check(t, source)
	}
	g := generator{rand.New(rand.NewSource(s.Seed))}
	for range s.Cases {
		s.check(t, g.source())
	}
	t.Logf("seed=%d generator=%s fixed=%d generated=%d paths=%v elapsed=%s", s.Seed, s.Generator, len(fixed), s.Cases, s.paths(), time.Since(start))
}

func (s searchSettings) check(t *testing.T, source string) {
	diff, err := s.compare(t, scalarCase{Source: source})
	if err != nil {
		t.Fatalf("%s: %v", source, err)
	}
	if diff == "" {
		return
	}
	dir := os.Getenv("MONKEY_SEARCH_DIR")
	if dir == "" {
		dir = t.ArtifactDir()
	}
	failure := searchFailure{Settings: s, Original: source, Signature: diff}
	reduced := failure.reduce(t)
	failure.save(t, dir, reduced)
	t.Fatalf("%s saved in %s (%d -> %d bytes)\noriginal: %sreduced: %s", diff, dir, len(source), len(reduced), source, reduced)
}
