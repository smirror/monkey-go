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
		cases, ok := remaining[m.Name]
		if !ok || len(cases) != len(m.Receivers) || !m.Evaluator || !m.VM {
			t.Fatalf("engine coverage mismatch: %+v", m)
		}
		delete(remaining, m.Name)
		for kind, tc := range cases {
			if !m.Supports(kind) {
				t.Fatalf("missing %s.%s registration", tc.receiver, m.Name)
			}
			t.Run(m.Name+"/"+tc.receiver, func(t *testing.T) {
				if op, ok := methods.Operation(m.Name); !ok || op != m.Name {
					t.Fatal("missing intrinsic operation")
				}
				if err := tc.checkOperand(m, bytecode.CollectionMemberOperand); err != nil {
					t.Fatal(err)
				}
				if err := tc.checkLowering(m); err != nil {
					t.Fatal(err)
				}
				tc.checkEngines(t, m.Name)
				tc.checkVerifier(t, m.Name, kind)
			})
		}
	}
	if len(remaining) > 0 {
		t.Fatalf("missing transform definitions: %v", slices.Sorted(maps.Keys(remaining)))
	}
}

func (tc transformCase) call(name string) string {
	return tc.source + "." + name + "(" + tc.callback + ")" + tc.consume
}

// Check the registry before compiling: a missing member would otherwise
// surface as a generic compiler arity failure, with no operand to decode.
func (tc transformCase) checkOperand(m methods.Transform, lookup func(string) (uint32, bytecode.MemberSpec, bool)) error {
	_, spec, ok := lookup(m.Name)
	if !ok || spec.Name != m.Name || int(spec.Arity) != m.Arity {
		return fmt.Errorf("bytecode: missing %s.%s with arity %d", tc.receiver, m.Name, m.Arity)
	}
	return nil
}

func (tc transformCase) checkLowering(m methods.Transform) error {
	program, reports := compiler.Compile(engine.AnalyzeTypes("transform.mk", tc.call(m.Name)))
	if len(reports) != 0 {
		return fmt.Errorf("compiler: %s.%s: %v", tc.receiver, m.Name, reports)
	}
	for pc := range len(program.Code) / bytecode.InstructionWidth {
		inst, err := bytecode.Decode(program.Code, pc)
		if err != nil {
			return err
		}
		if inst.Op != bytecode.CollectionMember {
			continue
		}
		spec, ok := bytecode.CollectionMemberSpec(inst.Arg)
		if ok && spec.Name == m.Name && int(spec.Arity) == m.Arity {
			return nil
		}
	}
	return fmt.Errorf("bytecode: missing %s.%s with arity %d", tc.receiver, m.Name, m.Arity)
}

func TestTransformMissingRegistration(t *testing.T) {
	withoutFilter := func(name string) (uint32, bytecode.MemberSpec, bool) {
		if name == "filter" {
			return 0, bytecode.MemberSpec{}, false
		}
		return bytecode.CollectionMemberOperand(name)
	}
	for _, m := range methods.Transforms() {
		if m.Name != "filter" {
			continue
		}
		err := transformCases[m.Name][types.Iterator].checkOperand(m, withoutFilter)
		if err == nil || err.Error() != "bytecode: missing Iterator.filter with arity 2" {
			t.Fatalf("unexpected registration diagnostic: %v", err)
		}
		t.Log(err)
		return
	}
	t.Fatal("missing filter definition")
}

func (tc transformCase) checkEngines(t *testing.T, name string) {
	t.Helper()
	stdin := "a\nbb\n"
	run := checkedPair(t, Case{Name: name, Stdin: &stdin})
	call := tc.source + "." + name + "("
	for args, want := range map[string]string{
		"":    "wrong number of arguments",
		"1":   "callback must be a function",
		"1,2": "wrong number of arguments",
	} {
		got := run(Step{File: "invalid.mk", Source: call + args + ")"})
		if len(got.Diagnostics) == 0 || !strings.Contains(got.Diagnostics[0].Message, want) {
			t.Fatalf("args %q: want %q, got %+v", args, want, got)
		}
	}
	got := run(Step{File: "valid.mk", Source: tc.call(name)})
	if len(got.Diagnostics) != 0 || got.Value == nil || got.Value.Inspect != tc.want {
		t.Fatalf("want %s, got %+v", tc.want, got)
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
	if kind == types.Stream {
		if err == nil {
			t.Fatal("verifier accepted Stream without contract")
		}
		_, err = verify.BuildWithStream(checked, opts, verify.StreamContract{Lines: []string{"a", "bb"}, End: "eof"})
	}
	if err != nil {
		t.Fatal(err)
	}
}

func checkTransformReceiver(t *testing.T, a *semantic.Analysis, name string, kind types.Kind) {
	t.Helper()
	for _, call := range a.Calls {
		if call.Kind == semantic.IntrinsicCall && call.Intrinsic == name && a.Types[call.Field().Left].Kind() == kind {
			return
		}
	}
	t.Fatalf("typechecker did not select %s for receiver kind %d", name, kind)
}

func TestTransformUserMethods(t *testing.T) {
	checkValue(t, `type Meter i64;method Meter.map(self)->Meter{self+1};method Meter.filter(self)->Meter{self+2};Meter(39).map().filter()`, "Meter(42)")
}
