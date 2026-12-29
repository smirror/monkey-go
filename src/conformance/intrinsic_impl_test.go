package conformance

import (
	"strings"
	"testing"
)

const sized = `interface Sized{len(self)->i64};`
const sizeOf = `fn size<T:Sized>(v:T){v.len()};`

func TestIntrinsicWitnesses(t *testing.T) {
	checkValue(t, sized+sizeOf+`
		impl String:Sized{}
		impl Array<i64>:Sized{}
		impl HashMap<String,i64>:Sized{}
		impl Tuple<i64,Bool>:Sized{}
		struct Box{value:i64}
		impl Box:Sized{len(self){self.value}}
		(size("雪🌱"),size([1]),size({"a":1}),size((1,true)),size(Box{value:42}))`,
		"(2, 1, 1, 2, 42)")
	checkValue(t, sized+`impl String:Sized{};impl Array<i64>:Sized{}
		struct Box{value:i64}
		impl Box:Sized{len(self){self.value}}
		fn pack<T:Sized>(v:T)->dyn Sized{v}
		let xs:Array<dyn Sized>=[pack("雪"),[1,2],Box{value:3}];
		xs.map(fn(x){x.len()})`, "[1, 2, 3]")
	checkValue(t, sized+`impl Array<i64>:Sized{};impl Array<String>:Sized{}
		let a:Array<i64>=[];let b:Array<String>=[]
		let x:dyn Sized=a;let y:dyn Sized=b;let z:dyn Sized=a;
		(x==z,x==y,x.len(),y.len())`, "(true, false, 0, 0)")
}

func TestIntrinsicIterable(t *testing.T) {
	const rows = `interface Rows {iter(self)->Iterator<i64>};impl Array<i64>:Rows{};impl Range:Rows{};`
	checkValue(t, rows+sized+`impl Array<i64>:Sized{}
		fn read<T:Rows+Sized>(x:T){x.iter().take(x.len()).collect()}
		let r:dyn Rows=range(3);
		(read([4,5]),r.iter().collect(),r.iter().take(1).collect())`,
		"([4, 5], [0, 1, 2], [0])")
	checkValue(t, `interface Text{len(self)->i64,iter(self)->Iterator<String>}
		impl String:Text{}
		let mut calls=0
		fn source()->dyn Text {calls+=1;"雪🌱"}
		let items=source().iter().collect();(items,calls,source().len(),calls)`,
		"([雪, 🌱], 1, 2, 2)")
}

func TestIntrinsicImplActivation(t *testing.T) {
	run := checkedPair(t, Case{Name: t.Name(), Entry: "main.mk", Modules: map[string]string{
		"sizes.mk": sized + sizeOf + `impl String:Sized{};{"Sized":Sized,"size":size}`,
		"other.mk": sized + sizeOf + `{"Sized":Sized,"size":size}`,
	}})
	first := run(Step{File: "main.mk", Source: `let api=import("sizes.mk");let x:dyn api.Sized="雪";api.size("abc")`})
	if first.Value == nil || first.Value.Inspect != "3" {
		t.Fatal(first)
	}
	got := run(Step{File: "next.mk", Source: `fn count<T:api.Sized>(x:T){x.len()};(count("a"),x.len())`})
	if got.Value == nil || got.Value.Inspect != "(1, 1)" {
		t.Fatal(got)
	}
	bad := run(Step{File: "later.mk", Source: `let second=import("other.mk");print(0);second.size("abc")`})
	assertImplFailure(t, bad, "missing explicit impl")
	foreign := run(Step{File: "last.mk", Source: `impl Array<i64>:api.Sized{}`})
	assertImplFailure(t, foreign, "only the module declaring")
}

func assertImplFailure(t *testing.T, got Outcome, message string) {
	t.Helper()
	if len(got.Diagnostics) == 0 || got.Stdout != "" {
		t.Fatalf("expected rejection before execution: %+v", got)
	}
	if !strings.Contains(got.Diagnostics[0].Message, message) {
		t.Fatalf("expected %q: %+v", message, got.Diagnostics)
	}
}

func TestIntrinsicImplExecutionOrder(t *testing.T) {
	run := checkedPair(t, Case{Name: t.Name()})
	first := run(Step{File: "declare.mk", Source: sized + sizeOf + `1/0;impl String:Sized{}`})
	assertImplFailure(t, first, "division by zero")
	second := run(Step{File: "before.mk", Source: `size("abc")`})
	assertImplFailure(t, second, "missing explicit impl")
	last := run(Step{File: "after.mk", Source: `impl String:Sized{};size("abc")`})
	if last.Value == nil || last.Value.Inspect != "3" {
		t.Fatal(last)
	}
}

func TestIntrinsicImplVisibility(t *testing.T) {
	for _, source := range []string{
		`size("abc");impl String:Sized{}`,
		`impl String:Sized{};type Title String;let title:Title="abc";size(title)`,
		`impl Array<i64>:Sized{};size(["abc"])`,
		`let x:dyn Sized="abc"`,
	} {
		assertImplFailure(t, compareChecked(t, sized+sizeOf+"print(0);"+source), "missing explicit impl")
	}
}
