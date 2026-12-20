package compiler_test

import (
	"reflect"
	"testing"

	"monkey-go/src/compiler"
	"monkey-go/src/engine"
	"monkey-go/src/fileio"
	"monkey-go/src/vm"
)

type checkedSources map[string]string

func (s checkedSources) ReadText(path string) (string, fileio.Failure) {
	if source, ok := s[path]; ok {
		return source, ""
	}
	return "", fileio.NotFound
}

func TestModuleLinkingAcrossUnits(t *testing.T) {
	files := checkedSources{
		"reader.mk": `interface Reader{read(self)->i64};struct P{x:i64};impl P:Reader{read(self){self.x}};{"P":P,"Reader":Reader}`,
		"box.mk":    `struct Box<T>{value:T};impl Box{const BASE=40;of(x:T)->Box<T>{Box<T>{value:x}};get(self)->T{self.value}};fn id<T>(x:T)->T{x};{"Box":Box,"id":id}`,
		"outer.mk":  `let b=import("box.mk");fn answer()->i64{b.id<i64>(40)+2};{"answer":answer}`,
	}
	for _, source := range []string{
		`let lib=import("reader.mk");let p=lib.P{x:42};p.read()`,
		`let lib=import("reader.mk");let p=lib.P{x:42};let r:dyn lib.Reader=p;r.read()`,
		`let lib=import("reader.mk");fn get<T:lib.Reader>(x:T)->i64{x.read()};get(lib.P{x:42})`,
		`let lib=import("box.mk");lib.Box<i64>.of(lib.Box<i64>.BASE+2).get()`,
		`let lib=import("box.mk");lib.id<i64>(lib.id(42))`,
		`let lib=import("outer.mk");lib.answer()`,
		`struct A{x:i64};impl A{const BASE=40;of(x:i64)->A{A{x:x}}};let a=A.of(A.BASE+2);a.x`,
	} {
		t.Run(source, func(t *testing.T) {
			analysis := engine.NewTypeSessionWithModules(engine.ModuleOptions{Source: files})
			checked := analysis.Analyze("entry.mk", source)
			if len(checked.Diagnostics) != 0 {
				t.Fatal(checked.Diagnostics)
			}
			units := analysis.CheckedModules()
			var session compiler.Session
			if len(units) > 0 {
				if _, reports := session.Compile(checked); len(reports) == 0 {
					t.Fatal("compiled import without a snapshot")
				}
				units = append(units, units[0])
			}
			p, reports := session.CompileWithModules(checked, units)
			if len(reports) != 0 {
				t.Fatal(reports)
			}
			if len(p.Modules) != len(analysis.CheckedModules()) {
				t.Fatal("duplicate module plan")
			}
			var replay compiler.Session
			again, diagnostics := replay.CompileWithModules(checked, units)
			if !reflect.DeepEqual(p, again) {
				t.Fatalf("same checked modules produced different bytecode: %v", diagnostics)
			}
			assertModuleAnswer(t, vm.Run(p))
		})
	}
}

func assertModuleAnswer(t *testing.T, got vm.Result) {
	t.Helper()
	if len(got.Diagnostics) != 0 {
		t.Fatal(got.Diagnostics)
	}
	if got.Value.Inspect() != "42" {
		t.Fatal(got.Value.Inspect())
	}
}
