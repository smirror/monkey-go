package conformance

import (
	"monkey-go/src/builtin"
	"monkey-go/src/effects"
	"monkey-go/src/fileio"
	"monkey-go/src/object"
	"reflect"
	"slices"
	"testing"
)

const replayFailure = `fn run(x:i64){
    defer print("last");
    defer { let cleanup=write_file("state","clean"); () }
    print(read_file("state"));
    let saved=write_file("state","busy");
    42/x
}
run(0)`

func replay(t *testing.T, p Profile, source string) ReplayReport {
	t.Helper()
	r, err := p.Replay("test.mk", source)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(r.Interpreter, r.VM) {
		t.Fatalf("interpreter %+v, VM %+v", r.Interpreter, r.VM)
	}
	return r
}

func checkReplayDependencies(t *testing.T, deps effects.Summary, kinds ...effects.Kind) {
	t.Helper()
	for _, k := range kinds {
		if len(deps[k]) == 0 {
			t.Errorf("missing %s", k)
		}
	}
}

func TestReplayFailure(t *testing.T) {
	p := NewProfile(FixedInputs{Files: map[string]string{"state": "ready"}, Read: true, Write: true})
	want := Observation{
		Outcome: Outcome{Stdout: "Ok(ready)\nlast\n", Diagnostics: []Diagnostic{{
			Kind: "runtime", Message: "division by zero", Location: Location{"test.mk", 6, 7},
			Stack: []Frame{{"run", Location{"test.mk", 8, 1}}},
		}}},
		Events: []Event{
			{Op: "read", Name: "state", Data: "ready"}, {Op: "stdout", Data: "Ok(ready)\n"},
			{Op: "write", Name: "state", Data: "busy"}, {Op: "failure", Site: Location{"test.mk", 6, 7}, Failure: "division by zero"},
			{Op: "defer", Site: Location{"test.mk", 3, 11}}, {Op: "write", Name: "state", Data: "clean"},
			{Op: "defer", Site: Location{"test.mk", 2, 11}}, {Op: "stdout", Data: "last\n"},
		}, Files: map[string]string{"state": "clean"},
	}
	for range 2 {
		r := replay(t, p, replayFailure)
		if err := r.Compare(want); err != nil {
			t.Fatal(err)
		}
		checkReplayDependencies(t, r.Dependencies, effects.FileRead, effects.FileWrite, effects.Stdout, effects.ArithmeticFailure)
		r.Interpreter.Files["state"] = "leak"
		if r.VM.Files["state"] != "clean" {
			t.Fatal("shared files")
		}
	}
}

func TestReplayFreshInputs(t *testing.T) {
	in := FixedInputs{Args: []string{"arg"}, Stdin: new("line\r\n"), Clock: new(int64(123))}
	p := NewProfile(in)
	in.Args[0] = "other"
	*in.Stdin = "changed"
	*in.Clock = 42
	const source = `import std.host as host; (args(), input("?"),input(),host.callI64("clock",0))`
	want := Observation{
		Outcome: Outcome{Value: &Value{"TUPLE", "([arg], Ok(Some(line)), Ok(None), Ok(123))"}, Stdout: "?"},
		Events: []Event{
			{Op: "args"}, {Op: "stdout", Data: "?"}, {Op: "stdin", Data: "line"},
			{Op: "stdin", Failure: "EOF"}, {Op: "clock", Data: "123"},
		},
	}
	for range 2 {
		r := replay(t, p, source)
		if err := r.Compare(want); err != nil {
			t.Fatal(err)
		}
		checkReplayDependencies(t, r.Dependencies, effects.Clock, effects.Random)
	}
}

func TestReplayUnsupported(t *testing.T) {
	const source = `import std.host as host; host.callI64("random",0)`
	for _, tc := range []struct {
		clock *int64
		want  string
	}{
		{nil, "Err(permission_denied)"}, {new(int64(5)), "Err(callback_failed)"},
	} {
		r := replay(t, NewProfile(FixedInputs{Clock: tc.clock}), source)
		if !slices.Contains(r.Excluded, "AOT I/O") || !slices.Contains(r.Excluded, "randomness") {
			t.Fatal(r.Excluded)
		}
		if r.VM.Value.Inspect != tc.want || r.Compare(r.Interpreter) == nil {
			t.Fatal(r.VM)
		}
		if !slices.Equal(r.VM.Events, []Event{{Op: "unsupported", Name: "random"}}) {
			t.Fatal(r.VM.Events)
		}
	}
}

func TestReplayInputKey(t *testing.T) {
	in := FixedInputs{Read: true, Files: map[string]string{"data": "one", "other": "\xff"}}
	first := NewProfile(in)
	key := first.InputKey()
	in.Files = map[string]string{"other": "\xff", "data": "one"}
	if NewProfile(in).InputKey() != key {
		t.Fatal("unstable file order")
	}
	second := NewProfile(in)
	in.Files["data"] = "two"
	if second.InputKey() != key {
		t.Fatal("borrowed file map")
	}
	changed := NewProfile(in)
	const source = `read_file("data")`
	previous := replay(t, first, source)
	next := replay(t, changed, source)
	cache := map[string]Observation{previous.InputKey: previous.VM}
	if _, reuse := cache[next.InputKey]; reuse {
		t.Fatal("changed file reused cached observation")
	}
	if next.VM.Value.Inspect != "Ok(two)" || previous.VM.Value.Inspect != "Ok(one)" {
		t.Fatal(previous, next)
	}
	in.Read = false
	if NewProfile(in).InputKey() == next.InputKey {
		t.Fatal("grant missing from key")
	}
}

func TestReplayGrants(t *testing.T) {
	const source = `import std.host as host; (read_file("data"),write_file("data","new"),input(),host.callI64("clock",0))`
	r := replay(t, NewProfile(FixedInputs{Files: map[string]string{"data": "old"}}), source)
	if r.VM.Value.Inspect != "(Err(permission_denied), Err(permission_denied), Err(input_unavailable), Err(permission_denied))" || r.VM.Files["data"] != "old" {
		t.Fatal(r.VM)
	}
	for _, e := range r.VM.Events {
		if e.Failure != "permission_denied" {
			t.Fatal(e)
		}
	}
}

func TestReplayBinaryGrants(t *testing.T) {
	const bytes = `import std.fs as fs; (fs.writeBytes("data",[42]),fs.readBytes("data"),write_file("../bad","oops"),read_file("go.mod"))`
	for _, write := range []bool{false, true} {
		r := replay(t, NewProfile(FixedInputs{Read: true, Write: write, Files: map[string]string{"data": "old"}}), bytes)
		want := "(Err(permission_denied), Ok([111, 108, 100]), Err(permission_denied), Err(not_found))"
		if write {
			want = "(Ok(1), Ok([42]), Err(invalid_path), Err(not_found))"
		}
		if r.VM.Value.Inspect != want || len(r.VM.Events) != 4 {
			t.Fatal(r.VM.Value, r.VM.Events)
		}
	}
}

func TestReplayCleanupFailure(t *testing.T) {
	const source = `fn fail(n:i64){print(1/n)}
 fn run(){defer print("done"); defer fail(0); defer print("start"); ()}
 run()`
	r := replay(t, Profile{}, source)
	var ops []string
	for _, e := range r.VM.Events {
		ops = append(ops, e.Op)
	}
	if !slices.Equal(ops, []string{"defer", "stdout", "defer", "failure", "defer", "stdout"}) || r.VM.Stdout != "start\ndone\n" {
		t.Fatal(r.VM)
	}
}

func TestReplayMismatch(t *testing.T) {
	p := NewProfile(FixedInputs{Read: true, Write: true, Files: map[string]string{"state": "ready"}})
	r := replay(t, p, replayFailure)
	want := r.Interpreter
	r.VM.Events[3], r.VM.Events[4] = r.VM.Events[4], r.VM.Events[3]
	if r.Compare(want) == nil {
		t.Fatal("failure after first cleanup accepted")
	}
	r.VM.Events = want.Events
	r.VM.Files["state"] = "busy"
	if r.Compare(want) == nil {
		t.Fatal("missed final state mismatch")
	}
	r.VM.Files = want.Files
	want.Stdout = "wrong"
	if r.Compare(want) == nil {
		t.Fatal("unanimous wrong output accepted")
	}
}

func TestReplayOversizedByteWrite(t *testing.T) {
	// Exercise the shared builtin directly without compiling a million literals.
	payload := &object.Array{Elements: make([]object.Object, fileio.MaxBinaryBytes+1)}
	for _, tc := range []struct {
		write   bool
		failure string
	}{
		{false, "permission_denied"}, {true, "too_large"},
	} {
		r := new(recorder)
		files := &fileio.Virtual{Files: map[string]string{"data": "old"}, Observe: r.file}
		write := builtin.WriteBytes(files.Access(false, tc.write))
		got := write(&object.String{Value: "data"}, payload)
		if got.Inspect() != "Err("+tc.failure+")" || files.Files["data"] != "old" {
			t.Fatal(got, files.Files)
		}
		want := []Event{{Op: "writeBytes", Name: "data", Failure: tc.failure}}
		if !slices.Equal(r.Events, want) {
			t.Fatal(r.Events)
		}
	}
}
