package conformance

import "testing"

func TestInterfaceComposition(t *testing.T) {
	const header = `interface Reader {read(self)->i64}
interface Adder {add(self,n:i64)->i64}
interface ReadAdder {Reader, Adder}
struct Cell {value:i64};`
	const separate = `impl Cell:Reader {read(self){self.value}}
impl Cell:Adder {add(self,n){self.value+n}};`
	const grouped = `impl Cell:ReadAdder { read(self){self.value} add(self,n){self.value+n} };`
	for _, tc := range []struct{ name, source, want string }{
		{"separate", separate + `fn f<T:ReadAdder>(x:T){x.add(2)};let x:dyn ReadAdder=Cell{value:40};(f(x),x.read())`, "(42, 40)"},
		{"grouped", grouped + `fn read<T:Reader>(x:T){x.read()};let c=Cell{value:40};let a:dyn Adder=c; (read(c),a.add(2))`, "(40, 42)"},
		{"diamond", separate + `interface More {ReadAdder, Reader};interface Both {Adder, More};let a:dyn Both=Cell{value:40};let b:dyn (Adder+Reader)=a;let c:dyn ReadAdder=b;(a==c,b.add(2))`, "(true, 42)"},
		{"receiver", grouped + `struct Box<T>{v:T};impl<T:ReadAdder> Box<T>:Reader {read(self){self.v.add(2)}};let x:dyn Reader=Box{v:Cell{value:40}};x.read()`, "42"},
		{"heterogeneous", separate + `struct N{v:i64};impl N:ReadAdder{read(self){self.v} add(self,n){self.v-n}};let a:Array<dyn ReadAdder>=[Cell{value:40},N{v:42}];a.map(fn(x){x.add(2)})`, "[42, 40]"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := header + tc.source
			checkValue(t, source, tc.want)
			checkValue(t, formatted(t, "composition.mk", source), tc.want)
		})
	}
}

func TestInterfaceCompositionModules(t *testing.T) {
	const builtins = `interface Sized{len(self)->i64};interface Rows{iter(self)->Iterator<i64>};export interface List{Sized, Rows};impl Array<i64>:List{}`
	const lib = `export interface Reader{read(self)->i64};export interface Adder{add(self,n:i64)->i64};export interface Both{Reader,Adder};export struct N{v:i64};impl N:Both{read(self){self.v} add(self,n){self.v+n}}`
	run := checkedPair(t, Case{Name: "composed contracts", Entry: "main.mk", Modules: map[string]string{"list.mk": builtins, "lib.mk": lib}})
	for _, tc := range []struct{ src, want string }{
		{`let m=import("lib.mk");interface Pair{m.Adder,m.Reader};let x:dyn Pair=m.N{v:40};x.add(2)`, "42"},
		{`fn f<T:m.Both>(a:T){a.read()};f(x)`, "40"},
		{`struct P{n:i64};impl P:m.Both{read(self){self.n} add(self,n){self.n+n}};let a:dyn Pair=P{n:40};a.add(2)`, "42"},
		{`let l=import("list.mk");let xs:dyn l.List=[40,2];(xs.len(),xs.iter().collect())`, "(2, [40, 2])"},
	} {
		got := run(Step{File: "main.mk", Source: tc.src})
		if got.Value == nil || got.Value.Inspect != tc.want {
			t.Fatalf("%s: %+v", tc.src, got)
		}
	}
	got := run(Step{File: "main.mk", Source: `interface Local{l.List};impl Array<i64>:Local{}`})
	assertImplFailure(t, got, "only the module declaring")
}

func TestCompositionImplExecutionOrder(t *testing.T) {
	const api = `interface A{a(self)->i64};interface B{b(self)->i64};interface Both{A,B};struct P{v:i64};`
	const impl = `impl P:Both{a(self){self.v} b(self){self.v+2}};`
	run := checkedPair(t, Case{Name: t.Name()})
	assertImplFailure(t, run(Step{File: "before.mk", Source: api + `1/0;` + impl}), "division by zero")
	for _, name := range []string{"A", "B"} {
		got := run(Step{File: "check.mk", Source: `let x:dyn ` + name + `=P{v:40}`})
		assertImplFailure(t, got, "missing explicit impl")
	}
	assertImplFailure(t, run(Step{File: "after.mk", Source: impl + `1/0`}), "division by zero")
	got := run(Step{File: "use.mk", Source: `let x:dyn Both=P{v:40};(x.a(),x.b())`})
	if got.Value == nil || got.Value.Inspect != "(40, 42)" {
		t.Fatalf("%+v", got)
	}
}
