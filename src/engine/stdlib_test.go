package engine

import (
	"maps"
	"monkey-go/src/diagnostic"
	"monkey-go/src/semantic"
	"slices"
	"testing"
)

func TestBytesExportOrder(t *testing.T) {
	s := NewTypeSessionWithModules(ModuleOptions{})
	result := s.Analyze("main.mk", `import std.bytes as b; b.u32LE(42)`)
	if len(result.Diagnostics) > 0 {
		t.Fatal(result.Diagnostics)
	}
	var names []string
	for _, item := range s.ModuleExports(s.CheckedModules()[0].Layout) {
		names = append(names, item.Name)
	}
	want := []string{"encodeUTF8", "decodeUTF8", "sha256", "u32LE", "u32BE", "readU32LE", "readU32BE"}
	if !slices.Equal(names, want) {
		t.Fatalf("std:bytes export order: %v", names)
	}
}

func TestStandardModuleCache(t *testing.T) {
	host := &countingModuleSource{reads: map[string]int{}, files: memoryModules{
		"std:seq":    `{"wrong":true}`,
		"app/seq.mk": `import std.seq as lib;{"n":lib.fold(range(4).iter(),0,fn(total,x){total+x})}`,
	}}
	s := NewTypeSessionWithModules(ModuleOptions{Source: host, Entry: "app/main.mk"})
	analyzeForkFixture(t, s, "42")
	if len(s.CheckedModules()) != 0 {
		t.Fatal("eager standard module load")
	}
	analyzeForkFixture(t, s, `import std.seq as seq;seq.zip([1],["a"])`)
	first := s.CheckedModules()
	if len(first) != 1 || len(host.reads) != 0 {
		t.Fatal("unexpected module source", host.reads)
	}
	analyzeForkFixture(t, s, `import std.seq as again;again.zip([true],[42])`)
	if !slices.Equal(first, s.CheckedModules()) {
		t.Fatal("changed snapshot")
	}
	analyzeForkFixture(t, s, `import seq as user;user.n`)
	if !maps.Equal(host.reads, map[string]int{"app/seq.mk": 1}) {
		t.Fatal(host.reads)
	}
	if len(s.CheckedModules()) != 2 {
		t.Fatal("nested import duplicated the library")
	}
}

func TestStandardPrimitivesStayPrivate(t *testing.T) {
	host := &countingModuleSource{reads: map[string]int{}, files: memoryModules{
		"std:math": `{"unexpected":true}`,
		"forge.mk": `{"f":mathSqrt}`,
	}}
	s := NewSession(Options{Typed: true, Modules: ModuleOptions{Source: host}})
	executeTypedWant(t, s, `import std.math as m;let root=m.sqrt;root(9.0)`, "Ok(3.0)")
	executeTypedWant(t, s, `from std.math import sqrt as again; (root==again,read_file("math.mk"))`, "(true, Err(permission_denied))")
	typedFailureWant(t, s, `mathSqrt(9.0)`, "identifier not found")
	d := checkDiagnostic(t, s.Execute("entry.mk", `import forge as forge`), semantic.DiagnosticKind, "identifier not found: mathSqrt")
	if d.Span.Source.Name != "forge.mk" || len(d.Stack) != 1 {
		t.Fatal(d)
	}
	if !maps.Equal(host.reads, map[string]int{"forge.mk": 1}) {
		t.Fatal(host.reads)
	}
}

func TestStandardModuleBoundaries(t *testing.T) {
	host := &countingModuleSource{reads: map[string]int{}}
	s := NewSession(Options{Typed: true, Modules: ModuleOptions{Source: host}})
	for _, name := range []string{"std:", "std:missing", "std:seq.mk", "std:../seq", "std:option/../seq"} {
		typedFailureWant(t, s, `import "`+name+`" as bad`, "unknown standard module")
	}
	checkDiagnostic(t, s.Execute("main.mk", `let p="std:"; import p + "seq" as dynamic`), diagnostic.Syntax, "newline or semicolon after import")
	typedFailureWant(t, s, `import std.seq as seq;seq.private`, "private")
	executeTypedWant(t, s, `import std.seq as m;import std.seq as again;m==again`, "true")
	if len(host.reads) != 0 {
		t.Fatal("standard import opened a host path", host.reads)
	}
	if len(s.modules.ready) != 1 {
		t.Fatal("standard module cache mismatch")
	}
}

func TestStandardFoldAndOptionInGoSession(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, `import std.seq as seq;seq.fold(range(4).iter(),0,fn(acc,x){acc+x})`, "6")
	executeTypedWant(t, s, `import std.option as opt;opt.andThen(some(21),fn(x){some(x*2)})`, "Some(42)")
	executeTypedWant(t, s, `read_file("seq.mk")`, "Err(permission_denied)")
	typedFailureWant(t, s, `import seq as userSeq`, "module loading is disabled")
}

func TestStandardFileAccessIsSeparate(t *testing.T) {
	host := &countingModuleSource{reads: map[string]int{}, files: memoryModules{
		"std:fs": `{"unsafe":true}`,
		"try.mk": `{"leak":fsReadBytes}`,
	}}
	s := NewSession(Options{Typed: true, Modules: ModuleOptions{Source: host}})
	executeTypedWant(t, s, `import std.fs as fs;let load=fs.readBytes;load("try.mk")`, "Err(permission_denied)")
	executeTypedWant(t, s, `fs.writeBytes("try.mk",[1,2])`, "Err(permission_denied)")
	if len(host.reads) != 0 {
		t.Fatal(host.reads)
	}
	typedFailureWant(t, s, `fsWriteBytes("data",[1])`, "identifier not found")
	d := checkDiagnostic(t, s.Execute("main.mk", `import try as try`), semantic.DiagnosticKind, "identifier not found: fsReadBytes")
	if d.Span.Source.Name != "try.mk" || len(d.Stack) != 1 {
		t.Fatal(d)
	}
	typedFailureWant(t, s, `fs.writeBytes("data",[256])`, "u8")
}

func TestStandardHostCall(t *testing.T) {
	s := NewSession(Options{Typed: true, CallI64: func(name string, n int64) (int64, bool) { return 2 * n, name == "twice" }})
	executeTypedWant(t, s, `import std.host as host;host.callI64("twice",21)`, "Ok(42)")
	executeTypedWant(t, s, `host.callI64("missing",4)`, "Err(callback_failed)")
	typedFailureWant(t, s, `hostCallI64("twice",21)`, "identifier not found")
	denied := NewSession(Options{Typed: true})
	executeTypedWant(t, denied, `import std.host as host;host.callI64("twice",21)`, "Err(permission_denied)")
}
