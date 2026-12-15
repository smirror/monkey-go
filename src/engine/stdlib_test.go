package engine

import (
	"slices"
	"testing"
)

func TestStandardModuleCache(t *testing.T) {
	host := &countingModuleSource{reads: map[string]int{}, files: memoryModules{
		"std:seq":    `{"wrong":true}`,
		"app/seq.mk": `let lib=import("std:seq");{"n":lib.fold(range(4).iter(),0,fn(total,x){total+x})}`,
	}}
	s := NewTypeSessionWithModules(ModuleOptions{Source: host, Entry: "app/main.mk"})
	analyze := func(source string) {
		t.Helper()
		if r := s.Analyze("main.mk", source); len(r.Diagnostics) != 0 {
			t.Fatal(r.Diagnostics)
		}
	}
	analyze("42")
	if len(s.CheckedModules()) != 0 {
		t.Fatal("eager standard module load")
	}
	analyze(`let seq=import("std:seq");seq.zip([1],["a"])`)
	first := s.CheckedModules()
	if len(first) != 1 || len(host.reads) != 0 {
		t.Fatal("unexpected module source", host.reads)
	}
	analyze(`import("std:seq").zip([true],[42])`)
	if !slices.Equal(first, s.CheckedModules()) {
		t.Fatal("changed snapshot")
	}
	analyze(`let user=import("seq.mk");user.n`)
	if len(host.reads) != 1 || host.reads["app/seq.mk"] != 1 {
		t.Fatal(host.reads)
	}
	if len(s.CheckedModules()) != 2 {
		t.Fatal("nested import duplicated the library")
	}
}

func TestStandardModuleBoundaries(t *testing.T) {
	host := &countingModuleSource{reads: map[string]int{}}
	s := NewSession(Options{Typed: true, Modules: ModuleOptions{Source: host}})
	for _, name := range []string{"std:", "std:missing", "std:seq.mk", "std:../seq", "std:option/../seq"} {
		typedFailureWant(t, s, `import("`+name+`")`, "unknown standard module")
	}
	typedFailureWant(t, s, `let p="std:seq";import(p)`, "literal module path")
	typedFailureWant(t, s, `import("std:seq").private`, "private")
	executeTypedWant(t, s, `let m=import("std:seq");m==import("std:seq")`, "true")
	if len(host.reads) != 0 {
		t.Fatal("standard import opened a host path", host.reads)
	}
	if len(s.modules.ready) != 1 {
		t.Fatal("standard module cache mismatch")
	}
}

func TestStandardFoldAndOptionInGoSession(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, `let seq=import("std:seq");seq.fold(range(4).iter(),0,fn(acc,x){acc+x})`, "6")
	executeTypedWant(t, s, `let opt=import("std:option");opt.andThen(some(21),fn(x){some(x*2)})`, "Some(42)")
	executeTypedWant(t, s, `read_file("seq.mk")`, "Err(permission_denied)")
	typedFailureWant(t, s, `import("seq.mk")`, "module loading is disabled")
}
