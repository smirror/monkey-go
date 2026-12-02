package conformance

import (
	"monkey-go/src/diagnostic"
	"monkey-go/src/engine"
	"monkey-go/src/object"
	"strings"
	"testing"
)

func interpreter(options engine.Options) Session {
	return engine.NewSession(options)
}

func TestInterpreterConformance(t *testing.T) {
	cases, err := Cases()
	if err != nil {
		t.Fatal(err)
	}
	if len(cases) == 0 {
		t.Fatal("no fixtures")
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			if err := c.Run(interpreter); err != nil {
				t.Fatal(err)
			}
		})
	}
}

type fixedSession struct {
	result engine.Result
}

func (s fixedSession) Execute(string, string) engine.Result { return s.result }

func TestSuiteDetectsMismatches(t *testing.T) {
	for _, tc := range []struct {
		name string
		want Outcome
	}{
		{"type", Outcome{Value: &Value{Type: "STRING", Inspect: "42"}}},
		{"value", Outcome{Value: &Value{Type: "INTEGER", Inspect: "43"}}},
		{"stdout", Outcome{Value: &Value{Type: "INTEGER", Inspect: "42"}, Stdout: "extra\n"}},
		{"diagnostic", Outcome{Diagnostics: []Diagnostic{{Kind: "runtime", Message: "failure"}}}},
		{"missing-value", Outcome{}},
	} {
		c := Case{Name: tc.name, Steps: []Step{{File: "test.mk", Source: "42", Want: tc.want}}}
		err := c.Run(func(engine.Options) Session {
			return fixedSession{result: engine.Result{Value: &object.Integer{Value: 42}}}
		})
		if err == nil {
			t.Fatalf("mismatch %s was ignored", tc.name)
		}
		if !strings.Contains(err.Error(), tc.name+" step 1") {
			t.Fatalf("missing case identity: %v", err)
		}
	}
}

func TestDiagnosticWithoutSource(t *testing.T) {
	c := Case{Name: "host", Steps: []Step{{Want: Outcome{Diagnostics: []Diagnostic{{Kind: "io", Message: "failed"}}}}}}
	if err := c.Run(func(engine.Options) Session {
		return fixedSession{result: engine.Result{Diagnostics: []diagnostic.Diagnostic{{Kind: diagnostic.IO, Message: "failed"}}}}
	}); err != nil {
		t.Fatal(err)
	}
}
