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
	return vmrepl.NewSessionWithModules(vm.Options{Stdout: o.Stdout, Stdin: o.Stdin, Args: o.Args, Files: o.Files}, o.Modules)
}

// Include diagnostics, source locations, frames and effects in the comparison.
func compareChecked(t *testing.T, source string) Outcome {
	t.Helper()
	run := func(factory Factory) Outcome {
		var out bytes.Buffer
		r := factory(engine.Options{Stdout: &out}).Execute("checked.mk", source)
		return snapshot(r, out.String())
	}
	want, got := run(checkedInterpreter), run(checkedVM)
	if !reflect.DeepEqual(got, want) {
		t.Fatal(outcomeMismatch(source, 0, got, want))
	}
	return got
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
