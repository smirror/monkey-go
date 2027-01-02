package conformance

import (
	"fmt"
	"maps"
	"monkey-go/src/effects"
	"monkey-go/src/engine"
	"monkey-go/src/fileio"
	"monkey-go/src/object"
	"monkey-go/src/programio"
	"monkey-go/src/token"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

// Event describes one logical operation, including failed file attempts.
type Event struct {
	Op, Name, Data, Failure string
	Site                    Location
}

type Observation struct {
	Outcome
	Events []Event
	Files  map[string]string
}

type ReplayReport struct {
	InputKey        string
	Dependencies    effects.Summary
	Interpreter, VM Observation
	Excluded        []string
}

// Replay checks dependencies without running program I/O, then executes once
// per managed engine. Static possibilities never turn into additional grants.
func (p Profile) Replay(file, source string) (ReplayReport, error) {
	r := ReplayReport{InputKey: p.InputKey(), Excluded: []string{"AOT I/O", "randomness"}}
	session := engine.NewTypeSession()
	checked := session.Analyze(file, source)
	if len(checked.Diagnostics) > 0 {
		return r, fmt.Errorf("check: %v", checked.Diagnostics)
	}
	report, err := effects.Analyze(file, checked, session.CheckedModules())
	if err != nil {
		return r, err
	}
	r.Dependencies = report[effects.ID{Module: file, Name: effects.Init}]
	step := Step{File: file, Source: source}
	r.Interpreter = p.run(checkedInterpreter, step)
	r.VM = p.run(checkedVM, step)
	return r, nil
}

// Compare uses an independent expectation: agreement alone is not a pass.
func (r ReplayReport) Compare(want Observation) error {
	if r.InputKey == "" {
		return fmt.Errorf("no replay")
	}
	if err := r.Interpreter.compare(want); err != nil {
		return fmt.Errorf("expectation -> interpreter: %w", err)
	}
	if err := r.VM.compare(want); err != nil {
		return fmt.Errorf("interpreter -> VM: %w", err)
	}
	return nil
}

func (o Observation) validate() error {
	for _, e := range o.Events {
		if e.Op == "unsupported" {
			return fmt.Errorf("unsupported host input %q", e.Name)
		}
	}
	if o.Value == nil && len(o.Diagnostics) == 0 {
		return fmt.Errorf("missing observation")
	}
	if len(o.Diagnostics) > 0 && o.Diagnostics[0].Kind != "runtime" {
		return fmt.Errorf("unexpected diagnostic: %+v", o.Diagnostics[0])
	}
	return nil
}

func (o Observation) compare(want Observation) error {
	if err := o.validate(); err != nil {
		return err
	}
	if !reflect.DeepEqual(o.Outcome, want.Outcome) {
		return outcomeMismatch("replay", 0, o.Outcome, want.Outcome)
	}
	if !slices.Equal(o.Events, want.Events) {
		return fmt.Errorf("events: got %+v; want %+v", o.Events, want.Events)
	}
	if !maps.Equal(o.Files, want.Files) {
		return fmt.Errorf("final files: got %q; want %q", o.Files, want.Files)
	}
	return nil
}

type recorder struct {
	Observation
	out   strings.Builder
	fault int // one-based event position, zero until the first fault
}

func (p Profile) run(factory Factory, step Step) Observation {
	r := new(recorder)
	files := &fileio.Virtual{Files: maps.Clone(p.inputs.Files), Observe: r.file}
	opts := r.options(p.inputs, files)
	result := factory(opts).Execute(step.File, step.Source)
	r.Outcome = snapshot(result, r.out.String())
	r.locateFailure()
	r.Files = files.Files
	return r.Observation
}

func (r *recorder) options(in FixedInputs, files *fileio.Virtual) engine.Options {
	opts := engine.Options{
		Args: in.Args, Stdout: r, Files: files.Access(in.Read, in.Write),
		Trace: object.RuntimeTrace{
			Args: func() { r.add(Event{Op: "args"}) }, Cleanup: r.cleanup,
			HostSelector: r.hostSelector,
		},
	}
	if in.Stdin != nil {
		opts.Stdin = programio.NewLines(strings.NewReader(*in.Stdin))
		opts.Stdin.Observe = r.read
	}
	if in.Clock != nil {
		opts.CallI64 = r.clock(*in.Clock)
	}
	return opts
}

func (r *recorder) add(e Event) { r.Events = append(r.Events, e) }

func (r *recorder) Write(data []byte) (int, error) {
	r.add(Event{Op: "stdout", Data: string(data)})
	return r.out.Write(data)
}

func (r *recorder) file(op, name, data string, failure fileio.Failure) {
	r.add(Event{Op: op, Name: name, Data: data, Failure: string(failure)})
}

func (r *recorder) read(line string, present bool, err error) {
	e := Event{Op: "stdin", Data: line}
	if !present {
		e.Failure = "EOF"
	}
	if err != nil {
		e.Failure = "io_error"
	}
	r.add(e)
}

func (r *recorder) hostSelector(name string) {
	if name != "clock" {
		r.add(Event{Op: "unsupported", Name: name})
	}
}

func (r *recorder) clock(tick int64) func(string, int64) (int64, bool) {
	return func(name string, _ int64) (int64, bool) {
		if name != "clock" {
			return 0, false
		}
		r.add(Event{Op: "clock", Data: strconv.FormatInt(tick, 10)})
		return tick, true
	}
}

// The first diagnostic supplies the fault kind and source location. Mark
// its position before any unwinding cleanup, not after Execute returns.
func (r *recorder) failure() {
	if r.fault == 0 {
		r.add(Event{Op: "failure"})
		r.fault = len(r.Events)
	}
}

func (r *recorder) locateFailure() {
	if len(r.Diagnostics) == 0 {
		return
	}
	r.failure()
	d := r.Diagnostics[0]
	r.Events[r.fault-1] = Event{Op: "failure", Site: d.Location, Failure: d.Message}
}

func (r *recorder) cleanup(site token.Span, failing bool) {
	if failing {
		r.failure()
	}
	r.add(Event{Op: "defer", Site: location(site)})
}
