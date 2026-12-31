package jit

import (
	"bytes"
	"fmt"
	"monkey-go/src/bytecode"
	"monkey-go/src/compiler"
	"monkey-go/src/engine"
	"monkey-go/src/vm"
	"testing"
)

// Executions are compared with a specification, not with each other. A tool
// error or missing observation must never look like a language fault.
type observation struct {
	Kind    string
	Value   string `json:",omitempty"`
	Line    int    `json:",omitempty"`
	Column  int    `json:",omitempty"`
	Problem string `json:",omitempty"`
}

type scalarCase struct {
	ID, Source string
	Want       observation
}

var routes = [...]string{"interpreter", "vm", "llc-O0", "llc-O2", "opt-O2+llc-O2"}

type observations [len(routes)]observation

func (o observation) missing() bool { return o.Kind == "" || o.Problem != "" }

// The interval is a diagnostic comparison, not a claim about root cause.
func firstMismatch(want observation, got observations) string {
	for i, o := range got {
		if o.missing() {
			return routes[i] + ": no valid observation"
		}
		if o == want {
			continue
		}
		if i == 0 {
			return baselineMismatch(got)
		}
		return routes[i-1] + " -> " + routes[i]
	}
	return ""
}

func baselineMismatch(got observations) string {
	for _, other := range got[1:] {
		if other != got[0] {
			return "expectation -> interpreter"
		}
	}
	return "expectation -> all paths (shared mismatch)"
}

func TestExecutionComparator(t *testing.T) {
	fault := observation{Kind: "division-by-zero", Line: 1, Column: 3}
	zero := observation{Kind: "i64", Value: "0"}
	all := observations{fault, fault, fault, fault, fault}
	if diff := firstMismatch(fault, all); diff != "" {
		t.Fatal(diff)
	}
	wrongValue := observations{zero, zero, zero, zero, zero}
	if diff := firstMismatch(observation{Kind: "i64", Value: "42"}, wrongValue); diff != "expectation -> all paths (shared mismatch)" {
		t.Fatalf("unanimous wrong value: %q", diff)
	}
	wrongType := wrongValue
	wrongType[2].Kind = "i32"
	if diff := firstMismatch(zero, wrongType); diff != "vm -> llc-O0" {
		t.Fatalf("wrong type: %q", diff)
	}
	for _, tc := range []struct {
		name  string
		path  int
		wrong observation
		diff  string
	}{
		{"lost fault after opt", 4, zero, "llc-O2 -> opt-O2+llc-O2"},
		{"wrong column", 3, observation{Kind: fault.Kind, Line: 1, Column: 4}, "llc-O0 -> llc-O2"},
		{"wrong line", 2, observation{Kind: fault.Kind, Line: 2, Column: 3}, "vm -> llc-O0"},
		{"reversed evaluation", 1, observation{Kind: "overflow", Line: 1, Column: 12}, "interpreter -> vm"},
		{"not run", 0, observation{}, "interpreter: no valid observation"},
		{"timeout", 2, observation{Problem: "deadline exceeded"}, "llc-O0: no valid observation"},
		{"unsupported", 3, observation{Problem: "unsupported"}, "llc-O2: no valid observation"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := all
			got[tc.path] = tc.wrong
			if diff := firstMismatch(fault, got); diff != tc.diff {
				t.Fatalf("got %q, want %q", diff, tc.diff)
			}
		})
	}
}

func TestExecutionContract(t *testing.T) {
	seen := map[string]bool{}
	for _, tc := range contractCases {
		if seen[tc.ID] {
			t.Fatalf("duplicate case ID: %s", tc.ID)
		}
		if tc.ID == "" || tc.Want.missing() {
			t.Fatalf("incomplete case: %+v", tc)
		}
		seen[tc.ID] = true
		t.Run(tc.ID, func(t *testing.T) {
			checkManaged(t, tc, "")
		})
	}
}

// Printing isn't supported by the scalar LLVM backend. Observe it only on
// engines that expose an output stream, including effects skipped by &&.
func TestOutputOrder(t *testing.T) {
	checkManaged(t, scalarCase{
		ID: "effect-order",
		Source: `fn mark(x:i64)->i64 { print(x); x }
			false && (mark(0) == 0); mark(1) + mark(2)`,
		Want: observation{Kind: "i64", Value: "3"},
	}, "1\n2\n")
}

func checkManaged(t *testing.T, tc scalarCase, stdout string) {
	t.Helper()
	program, reports := compiler.Compile(engine.AnalyzeTypes("jit.mk", tc.Source))
	if len(reports) != 0 {
		t.Fatal(reports)
	}
	for i, got := range observeManaged(tc.Source, program, stdout) {
		if got != tc.Want {
			t.Errorf("%s: got %+v, want %+v", routes[i], got, tc.Want)
		}
	}
}

func observeManaged(source string, program *bytecode.Program, stdout string) [2]observation {
	var interpOut, vmOut bytes.Buffer
	a := engine.NewSession(engine.Options{Typed: true, Stdout: &interpOut}).Execute("jit.mk", source)
	got := [2]observation{engineObservation(a.Value, a.Diagnostics), {Problem: "no bytecode"}}
	if program != nil {
		b := vm.RunWithOptions(program, vm.Options{Stdout: &vmOut})
		got[1] = engineObservation(b.Value, b.Diagnostics)
	}
	for i, output := range []string{interpOut.String(), vmOut.String()} {
		if output != stdout {
			got[i].Problem = fmt.Sprintf("stdout %q, want %q", output, stdout)
		}
	}
	return got
}
