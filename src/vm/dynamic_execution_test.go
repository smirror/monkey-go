package vm

import (
	"monkey-go/src/bytecode"
	"monkey-go/src/compiler"
	"monkey-go/src/engine"
	"monkey-go/src/object"
	"monkey-go/src/types"
	"testing"
)

func TestDynamicExecutionInMachine(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{`interface Size{len(self)->i64};impl String:Size{};let s:dyn Size="雪";s.len()`, "1"},
		{`let r:dyn R=P{x:42};r.read()`, "42"},
		{`let a:Array<dyn R>=[P{x:20},Q{x:11}];a.map(fn(r){r.read()})`, "[20, 22]"},
		{`fn read<T:R>(r:T)->i64{r.read()};let r:dyn R=P{x:42};(read(r),read(Q{x:21}))`, "(42, 42)"},
		{`let mut r:dyn R=P{x:20};let old=r;r=Q{x:21};(old.read(),r.read())`, "(20, 42)"},
		{`fn make<T:R>(v:T)->dyn R{v};make(P{x:42}).read()`, "42"},
	} {
		t.Run(tc.source, func(t *testing.T) {
			source := `interface R{read(self)->i64};struct P{x:i64};impl P:R{read(self){self.x}};struct Q{x:i64};impl Q:R{read(self){self.x*2}};` + tc.source
			checked := engine.AnalyzeTypes("dynamic.mk", source)
			if len(checked.Diagnostics) != 0 {
				t.Fatal(checked.Diagnostics)
			}
			program, reports := compiler.Compile(checked)
			if len(reports) != 0 {
				t.Fatal(reports)
			}
			result := Run(program)
			if len(result.Diagnostics) != 0 {
				t.Fatal(result.Diagnostics)
			}
			if result.Value.Inspect() != tc.want {
				t.Fatal(result.Value)
			}
		})
	}
}

func dynamicMachineFixture(t *testing.T) (*machine, *object.Record, bytecode.DynamicPackPlan) {
	t.Helper()
	layout, err := types.NewStruct("P", []types.Field{{Name: "x", Type: types.I64}})
	if err != nil {
		t.Fatal(err)
	}
	sig, err := types.Callable(nil, types.I64)
	if err != nil {
		t.Fatal(err)
	}
	contract, err := types.NewInterface("R", []types.Requirement{{Name: "read", Signature: sig}})
	if err != nil {
		t.Fatal(err)
	}
	value, ok := object.NewRecord(layout, []object.Object{&object.Integer{Value: 42}})
	if !ok {
		t.Fatal("record")
	}
	plan := bytecode.DynamicPackPlan{Layout: layout, Contract: contract}
	m := &machine{program: &bytecode.Program{DynamicPacks: []bytecode.DynamicPackPlan{plan}, DynamicCalls: []bytecode.DynamicCallPlan{{Contract: contract, Name: "read"}}, Functions: []bytecode.Function{{Arity: 1}, {Arity: 2}}}}
	return m, value, plan
}

func TestDynamicPackRejectsInvalidWitnesses(t *testing.T) {
	m, value, _ := dynamicMachineFixture(t)
	if m.packDynamic(0) == nil {
		t.Fatal("underflow accepted")
	}
	for _, witness := range []object.Object{&object.Integer{}, &compiledClosure{index: 99}, &compiledClosure{index: 1}} {
		m.stack = []object.Object{value, witness}
		if m.packDynamic(0) == nil {
			t.Fatal("invalid witness accepted")
		}
	}
	m.stack = []object.Object{&object.Integer{}, &compiledClosure{}}
	if m.packDynamic(0) == nil {
		t.Fatal("invalid receiver accepted")
	}
}

func TestDynamicResolveRejectsMissingWitness(t *testing.T) {
	m, value, plan := dynamicMachineFixture(t)
	if m.resolveDynamic(0) == nil {
		t.Fatal("underflow accepted")
	}
	m.stack = []object.Object{value}
	if m.resolveDynamic(0) == nil {
		t.Fatal("unpacked receiver accepted")
	}
	packed, ok := object.NewDynamicValue(plan.Contract, value)
	if !ok {
		t.Fatal("packing failed")
	}
	m.stack = []object.Object{packed}
	if m.resolveDynamic(0) == nil {
		t.Fatal("uninstalled witness accepted")
	}
}
