package jit

import (
	"context"
	"math"
	"math/rand"
	"monkey-go/src/conformance"
	"strings"
	"testing"
	"time"
)

// Promoted #560 witness: this expectation does not depend on the generator,
// an injected mutation, or agreement between engines.
func TestExecutionDiscardOverflow(t *testing.T) {
	checkManaged(t, scalarCase{
		ID:     "discard-overflow",
		Source: "fn f(x:i64)->i64 { (x + 1) * 0 }; f(9223372036854775807)",
		Want:   observation{Kind: "overflow", Line: 1, Column: 23},
	}, "")
}

func TestTypedGenerator(t *testing.T) {
	a := generator{rand.New(rand.NewSource(661))}
	b := generator{rand.New(rand.NewSource(661))}
	var corpus strings.Builder
	for range 32 {
		source := a.source()
		if source != b.source() {
			t.Fatal("unstable generator")
		}
		corpus.WriteString(source)
	}
	for _, part := range []string{"if ", "&&", "||", "<", "%", "9223372036854775807", "-9223372036854775808"} {
		if !strings.Contains(corpus.String(), part) {
			t.Errorf("missing %s", part)
		}
	}
}

func TestTypedInjection(t *testing.T) {
	s := searchSettings{Generator: generatorVersion, Depth: searchDepth, Seed: 661, DiscardProduct: true}
	witnesses := []string{
		conformance.ScalarCase{Body: "(x + 1) * 0"}.Source(math.MaxInt64),
		conformance.ScalarCase{Body: "if x > 0 { ((x + 1) * 0) + 41 } else { x }"}.Source(math.MaxInt64),
		conformance.ScalarCase{Body: "if x != 0 { ((9223372036854775807 + 1) * 0) + x } else { 42 }"}.Source(31415926),
	}
	const signature = "interpreter:overflow/0;vm:i64/1;"
	var failure searchFailure
	var reduced string
	start := time.Now()
	var before, after, detected int
	for _, source := range witnesses {
		diff, err := s.compare(t, scalarCase{Source: source})
		if err != nil || diff != signature {
			t.Fatalf("missed %s: %s %v", source, diff, err)
		}
		detected++
		failure = searchFailure{Settings: s, Original: source, Signature: diff}
		reduced = failure.reduce(t)
		t.Logf("bytes=%d->%d %s", len(source), len(reduced), reduced)
		before += len(source)
		after += len(reduced)
	}
	t.Logf("detected=%d/%d bytes=%d->%d elapsed=%s", detected, len(witnesses), before, after, time.Since(start))
	dir := t.ArtifactDir()
	failure.save(t, dir, reduced)
	if strings.Contains(reduced, "if ") || strings.Contains(reduced, "+ x") {
		t.Fatal(reduced)
	}
	if !strings.HasSuffix(reduced, "; f(0)\n") {
		t.Fatal(reduced)
	}
	replaySearch(t, dir)
}

func TestTypedReplayRequiresExactObservations(t *testing.T) {
	s := searchSettings{DiscardProduct: true}
	const signature = "interpreter:overflow/0;vm:i64/1;"
	source := conformance.ScalarCase{Body: "(x + 1) * 0"}.Source(math.MaxInt64)
	m := searchFailure{Settings: s, Signature: signature}
	m.ReducedResults = m.confirm(t, source)
	m.ReducedResults[1].Value = "42"
	if m.reproduce(t, source) == nil {
		t.Fatal("same outcome kinds, different VM value accepted")
	}
	m.ReducedResults[1].Value = "0"
	m.ReducedResults[0].Column++
	if m.reproduce(t, source) == nil {
		t.Fatal("changed fault position accepted")
	}
}

func TestTypedUnavailable(t *testing.T) {
	a := observation{Kind: "i64", Value: "0"}
	b := observation{Kind: "overflow", Line: 1, Column: 3}
	for _, problem := range []string{context.DeadlineExceeded.Error(), "unsupported"} {
		if diff, err := disagreement([]observation{a, b, {Problem: problem}}); err == nil || diff != "" {
			t.Errorf("counted %s as %s", problem, diff)
		}
	}
	for _, source := range []string{"1 + true", "1 << 2"} {
		if diff, err := (searchSettings{AOT: true}).compare(t, scalarCase{Source: source}); err == nil || diff != "" {
			t.Fatalf("accepted %s: %s", source, diff)
		}
	}
}

func TestTypedReductionGate(t *testing.T) {
	a := observation{Kind: "overflow", Line: 1, Column: 10}
	b := observation{Kind: "i64", Value: "0"}
	want, _ := disagreement([]observation{a, b, b})
	for _, got := range [][]observation{
		{a, b, a}, {a, b}, {b, b, b}, {a, {Kind: "division-by-zero"}, b},
	} {
		if diff, err := disagreement(got); err == nil && diff == want {
			t.Fatal(got)
		}
	}
	a.Column++
	if diff, err := disagreement([]observation{a, b, b}); err != nil || diff != want {
		t.Fatal("moving fault rejected")
	}
}
