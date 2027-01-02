package conformance

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"monkey-go/src/bytecode"
	"monkey-go/src/compiler"
	"monkey-go/src/engine"
	"monkey-go/src/methods"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
	"monkey-go/src/verify"
)

type transformCase struct {
	receiver, source, callback, consume, want string
}

var transformCases = map[string]map[types.Kind]transformCase{
	"map": {
		types.Array:    {"Array", "[1,2]", "fn(x){x+1}", "", "[2, 3]"},
		types.Matrix:   {"Matrix", "[1,2;3,4]", "fn(x){x+1}", ".flatten()", "[2, 3, 4, 5]"},
		types.Tensor:   {"Tensor", "Tensor.zeros<i64>([1,1,2])", "fn(x){x+1}", ".flatten()", "[1, 1]"},
		types.Iterator: {"Iterator", "[1,2].iter()", "fn(x){x+1}", ".collect()", "[2, 3]"},
		types.Stream:   {"Stream", "inputStream()", "fn(x){x.len()}", ".collect().unwrapOr([])", "[1, 2]"},
		types.Option:   {"Option", "some(1)", "fn(x){x+1}", ".unwrapOr(0)", "2"},
		types.None:     {"None", "none()", "fn(x:i64){1/0}", ".unwrapOr(0)", "0"},
		types.Result:   {"Result", `let r:Result<i64,Bool>=ok(1);r`, "fn(x){x+1}", ".unwrapOr(0)", "2"},
	},
	"filter": {
		types.Array:    {"Array", "[1,2]", "fn(x){x>1}", "", "[2]"},
		types.Iterator: {"Iterator", "[1,2].iter()", "fn(x){x>1}", ".collect()", "[2]"},
		types.Stream:   {"Stream", "inputStream()", "fn(x){x.len()>1}", ".collect().unwrapOr([]).len()", "1"},
	},
}

func TestTransformConsumers(t *testing.T) {
	remaining := maps.Clone(transformCases)
	for _, m := range methods.Transforms() {
		checkTransformCases(t, m, remaining)
		delete(remaining, m.Name)
	}
	if len(remaining) > 0 {
		t.Fatalf("missing transform definitions: %v", slices.Sorted(maps.Keys(remaining)))
	}
}

func checkTransformCases(t *testing.T, m methods.Transform, remaining map[string]map[types.Kind]transformCase) {
	t.Helper()
	cases, ok := remaining[m.Name]
	if !ok || len(cases) != len(m.Receivers) {
		t.Fatalf("receiver coverage mismatch: %+v", m)
	}
	if !m.Evaluator || !m.VM {
		t.Fatalf("engine coverage mismatch: %+v", m)
	}
	for kind, tc := range cases {
		t.Run(m.Name+"/"+tc.receiver, func(t *testing.T) {
			tc.checkConsumers(t, m, kind)
		})
	}
}

func (tc transformCase) checkConsumers(t *testing.T, m methods.Transform, kind types.Kind) {
	t.Helper()
	if op, ok := methods.Operation(m.Name); !ok || op != m.Name {
		t.Fatalf("missing intrinsic operation for %s", m.Name)
	}
	if !m.Supports(kind) {
		t.Fatalf("missing %s.%s registration", tc.receiver, m.Name)
	}
	if err := tc.checkOperand(m, bytecode.CollectionMemberOperand); err != nil {
		t.Fatal(err)
	}
	tc.checkLowering(t, m)
	tc.checkEngines(t, m.Name)
	tc.checkVerifier(t, m.Name, kind)
}

func (tc transformCase) call(name string) string {
	return tc.source + "." + name + "(" + tc.callback + ")" + tc.consume
}

func matchesTransform(spec bytecode.MemberSpec, m methods.Transform) bool {
	return spec.Name == m.Name && int(spec.Arity) == m.Arity
}

// Check the registry before compiling: a missing member would otherwise
// surface as a generic compiler arity failure, with no operand to decode.
func (tc transformCase) checkOperand(m methods.Transform, lookup func(string) (uint32, bytecode.MemberSpec, bool)) error {
	_, spec, ok := lookup(m.Name)
	if !ok || !matchesTransform(spec, m) {
		return fmt.Errorf("bytecode: missing %s.%s with arity %d", tc.receiver, m.Name, m.Arity)
	}
	return nil
}

func (tc transformCase) checkLowering(t *testing.T, m methods.Transform) {
	t.Helper()
	program, reports := compiler.Compile(engine.AnalyzeTypes("transform.mk", tc.call(m.Name)))
	if len(reports) != 0 {
		t.Fatalf("compiler: %s.%s: %v", tc.receiver, m.Name, reports)
	}
	found := false
	for pc := range len(program.Code) / bytecode.InstructionWidth {
		found = found || isTransformInstruction(t, program.Code, pc, m)
	}
	if !found {
		t.Fatalf("bytecode: missing %s.%s with arity %d", tc.receiver, m.Name, m.Arity)
	}
}

func isTransformInstruction(t *testing.T, code []byte, pc int, m methods.Transform) bool {
	t.Helper()
	inst, err := bytecode.Decode(code, pc)
	if err != nil {
		t.Fatal(err)
	}
	if inst.Op != bytecode.CollectionMember {
		return false
	}
	spec, ok := bytecode.CollectionMemberSpec(inst.Arg)
	return ok && matchesTransform(spec, m)
}

func TestTransformMissingRegistration(t *testing.T) {
	withoutFilter := func(name string) (uint32, bytecode.MemberSpec, bool) {
		if name == "filter" {
			return 0, bytecode.MemberSpec{}, false
		}
		return bytecode.CollectionMemberOperand(name)
	}
	transforms := methods.Transforms()
	i := slices.IndexFunc(transforms, func(m methods.Transform) bool { return m.Name == "filter" })
	if i < 0 {
		t.Fatal("missing filter definition")
	}
	err := transformCases["filter"][types.Iterator].checkOperand(transforms[i], withoutFilter)
	if err == nil || err.Error() != "bytecode: missing Iterator.filter with arity 2" {
		t.Fatalf("unexpected registration diagnostic: %v", err)
	}
	t.Log(err)
}

func (tc transformCase) checkEngines(t *testing.T, name string) {
	t.Helper()
	stdin := "a\nbb\n"
	run := checkedPair(t, Case{Name: name, Stdin: &stdin})
	tc.checkInvalidArgs(t, name, run)
	got := run(Step{File: "valid.mk", Source: tc.call(name)})
	if len(got.Diagnostics) != 0 {
		t.Fatal(got.Diagnostics)
	}
	if got.Value == nil || got.Value.Inspect != tc.want {
		t.Fatalf("want %s, got %+v", tc.want, got)
	}
}

func (tc transformCase) checkInvalidArgs(t *testing.T, name string, run func(Step) Outcome) {
	t.Helper()
	call := tc.source + "." + name + "("
	for args, want := range map[string]string{
		"":    "wrong number of arguments",
		"1":   "callback must be a function",
		"1,2": "wrong number of arguments",
	} {
		got := run(Step{File: "invalid.mk", Source: call + args + ")"})
		checkTransformDiagnostic(t, got, args, want)
	}
}

func checkTransformDiagnostic(t *testing.T, got Outcome, args, want string) {
	t.Helper()
	if len(got.Diagnostics) == 0 || !strings.Contains(got.Diagnostics[0].Message, want) {
		t.Fatalf("args %q: want %q, got %+v", args, want, got)
	}
}

func (tc transformCase) checkVerifier(t *testing.T, name string, kind types.Kind) {
	t.Helper()
	source := "fn f(){" + tc.call(name) + "==" + tc.want + "}"
	checked := engine.AnalyzeTypes("verify.mk", source)
	if len(checked.Diagnostics) != 0 {
		t.Fatal(checked.Diagnostics)
	}
	checkTransformReceiver(t, checked.Analysis, name, kind)
	opts := verify.Options{Function: "f", Prove: true}
	_, err := verify.Build(checked, opts)
	if kind == types.Stream && err == nil {
		t.Fatal("verifier accepted Stream without contract")
	}
	if kind == types.Stream {
		_, err = verify.BuildWithStream(checked, opts, verify.StreamContract{Lines: []string{"a", "bb"}, End: "eof"})
	}
	if err != nil {
		t.Fatal(err)
	}
}

func checkTransformReceiver(t *testing.T, a *semantic.Analysis, name string, kind types.Kind) {
	t.Helper()
	matches := func(call semantic.Call) bool {
		if call.Kind != semantic.IntrinsicCall || call.Intrinsic != name {
			return false
		}
		return a.Types[call.Field().Left].Kind() == kind
	}
	found := false
	for _, call := range a.Calls {
		found = found || matches(call)
	}
	if !found {
		t.Fatalf("typechecker did not select %s for receiver kind %d", name, kind)
	}
}

func TestTransformUserMethods(t *testing.T) {
	checkValue(t, `type Meter i64;method Meter.map(self)->Meter{self+1};method Meter.filter(self)->Meter{self+2};Meter(39).map().filter()`, "Meter(42)")
}
