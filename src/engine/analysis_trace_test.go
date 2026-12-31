package engine

import (
	"maps"
	"monkey-go/src/token"
	"monkey-go/src/types"
	"reflect"
	"slices"
	"testing"
)

func TestAnalysisTrace(t *testing.T) {
	files := memoryModules{
		"shared.mk":    `{"n":42}`,
		"app/left.mk":  `import "../shared.mk" as base; {"n":base.n}`,
		"app/right.mk": `import ".././shared.mk" as base; {"n":base.n}`,
		"app/bad.mk":   `let n:i64="bad"; {"n":n}`,
	}
	newSession := func() (*TypeSession, map[string]int) {
		source := &countingModuleSource{files: files, reads: make(map[string]int)}
		return NewTypeSessionWithModules(ModuleOptions{Source: source, Entry: "app/main.mk"}), source.reads
	}
	plain, plainReads := newSession()
	traced, reads := newSession()
	var events []string
	trace := func(phase, name string) { events = append(events, phase+" "+name) }
	const diamond = `import left as a; import right as b; a.n+b.n`
	want := plain.Analyze("main.mk", diamond)
	got := traced.analyzeTraced(token.Source{Name: "main.mk", Text: diamond}, trace)
	if len(got.Diagnostics)+len(want.Diagnostics) != 0 || !types.Equal(got.Type, want.Type) {
		t.Fatalf("diamond: %v vs %v", got, want)
	}
	expected := []string{
		"parse main.mk", "check main.mk",
		"load app/left.mk", "parse app/left.mk", "check app/left.mk",
		"load shared.mk", "parse shared.mk", "check shared.mk",
		"check app/left.mk", "check main.mk",
		"load app/right.mk", "parse app/right.mk", "check app/right.mk", "check main.mk",
	}
	if !slices.Equal(events, expected) {
		t.Fatalf("diamond: %v", events)
	}
	if !maps.Equal(reads, plainReads) || reads["shared.mk"] != 1 {
		t.Fatalf("reads %v vs %v", reads, plainReads)
	}
	checkTraceFailure(t, plain, traced, files)
	if !slices.Equal(events, expected) {
		t.Fatal("successful submission leaked its trace", events)
	}
}

func checkTraceFailure(t *testing.T, plain, traced *TypeSession, files memoryModules) {
	t.Helper()
	var events []string
	trace := func(phase, name string) { events = append(events, phase+" "+name) }
	const bad = `import bad as c; c.n`
	want := plain.Analyze("main.mk", bad)
	got := traced.analyzeTraced(token.Source{Name: "main.mk", Text: bad}, trace)
	if len(got.Diagnostics) == 0 || !reflect.DeepEqual(got.Diagnostics, want.Diagnostics) {
		t.Fatalf("diagnostics: %v vs %v", got.Diagnostics, want.Diagnostics)
	}
	if !slices.Equal(events, []string{"parse main.mk", "check main.mk", "load app/bad.mk", "parse app/bad.mk", "check app/bad.mk", "check main.mk"}) {
		t.Fatalf("error: %v", events)
	}
	events = nil
	files["app/bad.mk"] = `{"n":1}`
	checkUntracedRetry(t, traced.Fork(), traced, plain)
	if len(events) != 0 {
		t.Fatal(events)
	}
}

func checkUntracedRetry(t *testing.T, sessions ...*TypeSession) {
	t.Helper()
	for _, session := range sessions {
		if session.modules.trace != nil {
			t.Fatal("committed graph retained trace")
		}
		result := session.Analyze("main.mk", `import bad as c; a.n+b.n+c.n`)
		if len(result.Diagnostics) != 0 || !types.Equal(result.Type, types.I64) {
			t.Fatalf("retry: %v", result)
		}
	}
}
