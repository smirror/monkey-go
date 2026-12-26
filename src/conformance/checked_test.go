package conformance

import (
	"bytes"
	"reflect"
	"testing"

	"monkey-go/src/engine"
	"monkey-go/src/vm"
	"monkey-go/src/vmrepl"
)

func checkedInterpreter(options engine.Options) Session {
	options.Typed = true
	return engine.NewSession(options)
}

func checkedVM(o engine.Options) Session {
	return vmrepl.NewSessionWithModules(vm.Options{Stdout: o.Stdout, Stdin: o.Stdin, Args: o.Args, Files: o.Files, CallI64: o.CallI64}, o.Modules)
}

// Each side owns its own input cursor, output and session. Also compare the
// complete diagnostic spans and retained source snapshots behind the fixture.
func checkedPair(t *testing.T, c Case) func(Step) Outcome {
	var left, right bytes.Buffer
	interp := checkedInterpreter(c.options(&left))
	machine := checkedVM(c.options(&right))
	index := 0
	return func(step Step) Outcome {
		t.Helper()
		index++
		left.Reset()
		right.Reset()
		a := interp.Execute(step.File, step.Source)
		b := machine.Execute(step.File, step.Source)
		want, got := snapshot(a, left.String()), snapshot(b, right.String())
		if !reflect.DeepEqual(got, want) {
			t.Fatal(outcomeMismatch(c.Name, index-1, got, want))
		}
		if !reflect.DeepEqual(a.Diagnostics, b.Diagnostics) {
			t.Fatalf("%s: diagnostic spans differ: interpreter %+v, VM %+v", step.Source, a.Diagnostics, b.Diagnostics)
		}
		return got
	}
}

func compareChecked(t *testing.T, source string) Outcome {
	t.Helper()
	return checkedPair(t, Case{Name: source})(Step{File: "checked.mk", Source: source})
}

func checkValue(t *testing.T, source, want string) {
	t.Helper()
	got := compareChecked(t, source)
	if len(got.Diagnostics) > 0 {
		t.Fatalf("%s: %v", source, got.Diagnostics)
	}
	if got.Value == nil || got.Value.Inspect != want {
		t.Fatalf("%s: got %+v, want %s", source, got.Value, want)
	}
}
