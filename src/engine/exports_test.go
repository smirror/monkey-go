package engine

import (
	"monkey-go/src/types"
	"slices"
	"testing"
)

func TestModuleExports(t *testing.T) {
	const lib = `interface Read { get(self)->i64 }
alias Count = i64
type OrderId = i64
struct Pair<T> { value:T }
alias List<T> = [T]
enum Box<K,V> { Empty, Full(K,V) }
fn id<T>(v:T) -> T { v }
let secret = 40
{"Read":Read,"Count":Count,"OrderId":OrderId,"Box":Box,"Pair":Pair,"List":List,"identifier":id,"answer":secret+2,"item":[secret][0]}`
	file := &countingModuleSource{reads: map[string]int{}, files: memoryModules{"lib.mk": lib}}
	s := NewTypeSessionWithModules(ModuleOptions{Source: file})
	result := s.Analyze("entry.mk", `let lib=import("lib.mk");import("./lib.mk").identifier(42)`)
	if len(result.Diagnostics) > 0 || len(result.Imports) != 2 {
		t.Fatal(result.Diagnostics, result.Imports)
	}
	ns := s.CheckedModules()[0].Layout
	file.files["lib.mk"] = "invalid"
	got := s.ModuleExports(ns)
	checkExportDetails(t, got, lib)
	got[0].Name = "changed"
	if s.ModuleExports(ns)[0].Name != "Read" || file.reads["lib.mk"] != 1 {
		t.Fatal("inspection changed or reread the module")
	}
}

func checkExportDetails(t *testing.T, got []ModuleExport, lib string) {
	t.Helper()
	var signatures []string
	for _, e := range got {
		signatures = append(signatures, e.Signature)
	}
	want := []string{"interface Read", "type Count (i64)", "type OrderId", "type Box<K,V>", "type Pair<T>", "alias List<T> = Array<T>", "identifier: fn<T>(T)->T", "answer: i64", "item: None | i64"}
	if !slices.Equal(signatures, want) {
		t.Fatal(signatures)
	}
	for i, line := range []int{1, 2, 3, 6, 4, 5, 7, 9, 9} {
		site := got[i].Definition
		if site.Start.Line != line || site.Source.Text != lib {
			t.Fatal(got[i])
		}
	}
}

func TestDeclaredModuleExportSites(t *testing.T) {
	const lib = `export interface Read { get(self)->i64 }
export alias Count = i64
export type OrderId = i64
export struct Pair<T> { value:T }
export alias List<T> = [T]
export enum Box<K,V> { Empty, Full(K,V) }
export fn id<T>(v:T) -> T { v }
let private = 1
export const answer = 42`
	s := NewTypeSessionWithModules(ModuleOptions{Source: snapshotSources{"lib.mk": lib}})
	result := s.Analyze("main.mk", `import("lib.mk").id(42)`)
	if len(result.Diagnostics) != 0 {
		t.Fatal(result.Diagnostics)
	}
	got := s.ModuleExports(s.CheckedModules()[0].Layout)
	want := []string{"Read", "Count", "OrderId", "Pair", "List", "Box", "id", "answer"}
	if len(got) != len(want) {
		t.Fatal(got)
	}
	for i, line := range []int{1, 2, 3, 4, 5, 6, 7, 9} {
		if got[i].Name != want[i] || got[i].Definition.Start.Line != line {
			t.Fatal(got[i])
		}
	}
}

func TestModuleExportIsolation(t *testing.T) {
	opts := ModuleOptions{Source: snapshotSources{"lib.mk": `{"x":42}`, "empty.mk": `{}`}}
	first, second := NewTypeSessionWithModules(opts), NewTypeSessionWithModules(opts)
	for _, s := range []*TypeSession{first, second} {
		r := s.Analyze("entry.mk", `let a=import("lib.mk");let b=import("empty.mk");a.x`)
		if len(r.Diagnostics) != 0 {
			t.Fatal(r.Diagnostics)
		}
	}
	var empty TypeSession
	layouts := first.CheckedModules()
	if len(empty.ModuleExports(layouts[0].Layout)) != 0 {
		t.Fatal("empty session exposed a module")
	}
	for _, ns := range []*types.Type{nil, types.I64, layouts[0].Layout, layouts[1].Layout, second.CheckedModules()[1].Layout} {
		if got := second.ModuleExports(ns); len(got) != 0 {
			t.Fatal(ns, got)
		}
	}
}
