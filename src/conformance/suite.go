// Package conformance runs engine-independent behavioral fixtures.
package conformance

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"monkey-go/src/diagnostic"
	"monkey-go/src/engine"
	"monkey-go/src/fileio"
	"monkey-go/src/programio"
	"monkey-go/src/token"
	"reflect"
	"strings"
)

//go:embed cases.json
var fixtures []byte

// Session is the stable execution boundary. A VM adapter can implement it
// without exposing bytecode, stacks, or interpreter AST internals.
type Session interface {
	Execute(filename, source string) engine.Result
}

type Factory func(engine.Options) Session

type Case struct {
	Name    string            `json:"name"`
	Steps   []Step            `json:"steps"`
	Modules map[string]string `json:"modules,omitempty"`
	Entry   string            `json:"entry,omitempty"`
	Stdin   *string           `json:"stdin,omitempty"`
}

type Step struct {
	File   string  `json:"file"`
	Source string  `json:"source"`
	Want   Outcome `json:"want"`
}

type Outcome struct {
	Value       *Value       `json:"value,omitempty"`
	Stdout      string       `json:"stdout,omitempty"`
	Diagnostics []Diagnostic `json:"diagnostics,omitempty"`
}

type Value struct {
	Type    string `json:"type"`
	Inspect string `json:"inspect"`
}

type Location struct {
	File   string `json:"file"`
	Line   int    `json:"line"`
	Column int    `json:"column"`
}

type Frame struct {
	Name string `json:"name"`
	Location
}

type Diagnostic struct {
	Kind    string `json:"kind"`
	Message string `json:"message"`
	Location
	Stack []Frame `json:"stack,omitempty"`
}

func Cases() ([]Case, error) {
	var cases []Case
	err := json.Unmarshal(fixtures, &cases)
	return cases, err
}

// Run constructs an independent session per case and preserves state only
// across that case's steps. Output is compared per submission.
func (c Case) Run(factory Factory) error {
	var out bytes.Buffer
	session := factory(c.options(&out))
	for i, step := range c.Steps {
		out.Reset()
		result := session.Execute(step.File, step.Source)
		got := snapshot(result, out.String())
		if !reflect.DeepEqual(got, step.Want) {
			return outcomeMismatch(c.Name, i, got, step.Want)
		}
	}
	return nil
}

type fixtureModules map[string]string

func (m fixtureModules) ReadText(name string) (string, fileio.Failure) {
	if source, ok := m[name]; ok {
		return source, ""
	}
	return "", fileio.NotFound
}

func (c Case) options(out io.Writer) engine.Options {
	options := engine.Options{Stdout: out}
	if c.Modules != nil {
		options.Modules = engine.ModuleOptions{Source: fixtureModules(c.Modules), Entry: c.Entry}
	}
	if c.Stdin != nil {
		options.Stdin = programio.NewLines(strings.NewReader(*c.Stdin))
	}
	return options
}

func snapshot(result engine.Result, stdout string) Outcome {
	got := Outcome{Stdout: stdout}
	if result.Value != nil {
		got.Value = &Value{Type: string(result.Value.Type()), Inspect: result.Value.Inspect()}
	}
	for _, report := range result.Diagnostics {
		got.Diagnostics = append(got.Diagnostics, snapshotDiagnostic(report))
	}
	return got
}

func snapshotDiagnostic(report diagnostic.Diagnostic) Diagnostic {
	d := Diagnostic{Kind: string(report.Kind), Message: report.Message, Location: location(report.Span)}
	for _, frame := range report.Stack {
		d.Stack = append(d.Stack, Frame{Name: frame.Name, Location: location(frame.Span)})
	}
	return d
}

func location(span token.Span) Location {
	result := Location{Line: span.Start.Line, Column: span.Start.Column}
	if span.Source != nil {
		result.File = span.Source.Name
	}
	return result
}

func outcomeMismatch(name string, step int, got, want Outcome) error {
	// Outcome consists entirely of strings, integers and serializable records.
	actual, _ := json.Marshal(got)
	expected, _ := json.Marshal(want)
	return fmt.Errorf("%s step %d: got %s; want %s", name, step+1, actual, expected)
}
