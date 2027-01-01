package effects_test

import (
	"testing"

	"monkey-go/src/effects"
	"monkey-go/src/engine"
)

const inferenceEntry = "main.mk"

func inferSummary(t *testing.T, source, name string) effects.Summary {
	t.Helper()
	root := engine.AnalyzeTypes(inferenceEntry, source)
	if root.Next == nil || len(root.Diagnostics) != 0 {
		t.Fatalf("typechecking %s: %v", source, root.Diagnostics)
	}
	report, err := effects.Analyze(inferenceEntry, root, nil)
	if err != nil {
		t.Fatal(err)
	}
	id := effects.ID{Module: inferenceEntry, Name: name}
	summary, ok := report[id]
	if !ok {
		t.Fatalf("missing summary for %v", id)
	}
	return summary
}

func TestChangingOnlyCallee(t *testing.T) {
	const caller = `fn caller(){load()}`
	pure := inferSummary(t, `fn load(){42};`+caller, "caller")
	read := inferSummary(t, `fn load(){read_file("data");42};`+caller, "caller")
	if len(pure) != 0 || len(read[effects.FileRead]) == 0 {
		t.Errorf("caller before: %v, after adding read_file: %v", pure, read)
	}
}

func TestMutualRecursionWitness(t *testing.T) {
	summary := inferSummary(t, `
		fn even(n:i64)->Bool{if n==0{true}else{odd(n-1)}}
		fn odd(n:i64)->Bool{print(n);if n==0{false}else{even(n-1)}}
		fn start(){even(4)}`, "start")
	path := summary[effects.Stdout]
	want := []string{"start", "even", "odd"}
	if len(path) != len(want) {
		t.Fatalf("stdout witness: got %v, want owners %v", path, want)
	}
	for i, name := range want {
		if path[i].Owner != (effects.ID{Module: inferenceEntry, Name: name}) {
			t.Errorf("step %d: got %v, want owner %s", i, path[i], name)
		}
	}
}

func TestCallbackDoesNotLeakToAnotherCaller(t *testing.T) {
	const source = `fn apply(cb:fn()->i64){cb()};fn read(){readFile("config");1};fn pure(){1};
	fn a(){apply(read)};fn b(){apply(pure)}`
	a, b := inferSummary(t, source, "a"), inferSummary(t, source, "b")
	if len(a[effects.FileRead]) == 0 || len(b[effects.FileRead]) != 0 {
		t.Fatalf("a: %v b: %v", a, b)
	}
}

func TestInferredEffects(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		want         effects.Kind // empty for a pure function
	}{
		{"local assignment", `fn f(){let mut x=0;x=1;x}`, ""},
		{"captured assignment", `fn f(){let mut x=0;fn set(){x=1};set();x}`, effects.StateWrite},
		{"division by zero", `fn f(){1/0}`, effects.ArithmeticFailure},
		{"skip print", `fn noisy(){print(1);true};fn f(){false && noisy()}`, ""},
		{"skip division", `fn f(){false && (1/0 == 0)}`, ""},
		{"unresolved callback", `fn f(cb:fn()->i64){cb()}`, effects.Unknown},
		{"known callback", `fn apply(cb:fn()->i64){cb()};fn noisy(){print(1);42};fn f(){apply(noisy)}`, effects.Stdout},
		{"by name", `fn twice(lazy x:i64){(x,x)};fn noisy(){print(1);42};fn f(){twice(noisy())}`, effects.Stdout},
		{"defer call", `fn f(){defer print(1);42}`, effects.Stdout},
		{"defer block", `fn f(){defer {print(1)};42}`, effects.Stdout},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := inferSummary(t, tc.source, "f")
			if tc.want == "" {
				if len(got) != 0 {
					t.Errorf("want no effects, got %v", got)
				}
			} else if len(got[tc.want]) == 0 {
				t.Errorf("want witness for %s, got %v", tc.want, got)
			}
		})
	}
}
