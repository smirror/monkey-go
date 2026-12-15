package vm

import (
	"monkey-go/src/bytecode"
	"monkey-go/src/compiler"
	"monkey-go/src/engine"
	"monkey-go/src/object"
	"monkey-go/src/types"
	"testing"
)

func TestGenericMemberDispatch(t *testing.T) {
	checked := engine.AnalyzeTypes("vm.mk", `struct Box[T]{value:T};impl Box{f[U](x:U)->U{x}};let f=Box[String].f;let g=Box[i64].f;let parse=u8.parse;(f(true),g(42),f(42),f==g,parse("42"))`)
	if len(checked.Diagnostics) != 0 {
		t.Fatal(checked.Diagnostics)
	}
	p, reports := compiler.Compile(checked)
	if len(reports) != 0 {
		t.Fatal(reports)
	}
	got := Run(p)
	if len(got.Diagnostics) != 0 {
		t.Fatal(got.Diagnostics)
	}
	if got.Value.Inspect() != "(true, 42, 42, true, Ok(42))" {
		t.Fatal(got.Value)
	}
	checkMalformedGenericDispatch(t, p)
}

func checkMalformedGenericDispatch(t *testing.T, p *bytecode.Program) {
	t.Helper()
	m := machine{program: p}
	if m.resolveGeneric(0) == nil {
		t.Fatal("missing template")
	}
	m.stack = []object.Object{&object.Integer{Value: 1}}
	if m.bindOwner(1) == nil {
		t.Fatal("integer template")
	}
	m.stack[0] = &compiledClosure{}
	if m.resolveGeneric(0) == nil {
		t.Fatal("empty closure")
	}
	m.stack[0] = &compiledClosure{template: 2}
	if m.bindOwner(1) == nil {
		t.Fatal("wrong parent")
	}
	m.stack[0] = &compiledClosure{template: 1}
	if m.resolveGeneric(0) == nil {
		t.Fatal("no dispatch target")
	}
}

func TestTemplatesAppendOnly(t *testing.T) {
	old := []bytecode.Template{{Instances: map[types.ID]uint32{"a": 0}}}
	next := []bytecode.Template{{Instances: map[types.ID]uint32{"a": 0, "b": 1}}}
	if !extendsTemplates(old, next) {
		t.Fatal("valid extension")
	}
	if extendsTemplates(next, old) || extendsTemplates(old, nil) {
		t.Fatal("deleted case")
	}
	next[0].Instances["a"] = 2
	if extendsTemplates(old, next) {
		t.Fatal("changed target")
	}
	next[0].Instances["a"] = 0
	next[0].Parent = 1
	if extendsTemplates(old, next) {
		t.Fatal("changed parent")
	}
}
