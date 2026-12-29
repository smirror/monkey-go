package conformance

import (
	"strings"
	"testing"
)

const naturals = `Iterator.unfold(0,fn(n){some((n,n+1))})`

func TestUnfoldTraversal(t *testing.T) {
	checkValue(t, `let it=`+naturals+`;let alias=it
		let mut sum=0
		for i in it.take(2){for j in alias.take(3){sum+=i*10+j}}
		(sum, it==alias, alias.take(2).collect())`, "(36, true, [0, 1])")
	checkValue(t, `let mut xs=[1,2]
		let it=Iterator.unfold(xs,fn(a){some((a.first()?,a[1:]))})
		xs[0]=10;
		(it.collect(),xs)`, "([1, 2], [10, 2])")
	checkValue(t, `let mut calls=0
		let it=Iterator.unfold(0,fn(n){calls+=1;some((calls,n+1))})
		let empty=it.take(0).collect()
		for x in it{break}
		(empty,calls,it.take(2).collect(),calls)`, "([], 1, [2, 3], 3)")
	checkValue(t, `let it=Iterator.unfold(0,fn(n){some((none(),n+1))})
		it.take(1).collect()`, "[None]")
	checkValue(t, `Iterator<String>.unfold(0,fn(n){none()}).collect()`, "[]")
	checkValue(t, `fn step<T>(x:T)->Option<Tuple<T,T>>{some((x,x))}
		Iterator.unfold("a",step).take(2).collect()`, "[a, a]")
}

func TestUnfoldEvaluationOrder(t *testing.T) {
	checkValue(t, `let mut log=""
		fn seed(){log=log+"S";0}
		fn step(){log=log+"F";fn(n:i64){log=log+"N";some((n,n+1))}}
		let it=Iterator.unfold(seed(),step());
		(log,it.take(1).collect(),log,it.take(1).collect(),log)`,
		"(SF, [0], SFN, [0], SFNN)")
}

func TestExplicitIteratorSources(t *testing.T) {
	checkValue(t, `let it="雪🌱é".iter(); (it.take(2).collect(),it.collect())`, "([雪, 🌱], [雪, 🌱, e, ́])")
	checkValue(t, `{3:33,1:11,2:22}.entries().iter().collect()`, "[(1, 11), (2, 22), (3, 33)]")
	checkValue(t, `interface Rows{iter(self)->Iterator<i64>}
		struct Counter{start:i64}
		impl Counter:Rows{iter(self){Iterator.unfold(self.start,fn(n){some((n,n+1))})}}
		let rows:dyn Rows=Counter{start:41}
		rows.iter().take(2).collect()`, "[41, 42]")
	checkValue(t, `struct Box{x:i64};method Box.unfold(self,n:i64){self.x+n}
		Box{x:40}.unfold(2)`, "42")
}

func TestUnfoldRejections(t *testing.T) {
	for _, source := range []string{
		`for x in "abc" {}`, `for x in input_stream() {}`, `for x in {1:2} {}`,
		`struct MyRows{};method MyRows.iter(self){[1].iter()};let rows=MyRows{};for x in rows {}`,
		`(1,true).iter()`, `Iterator.unfold(1)`, `Iterator.unfold(1,fn(n){some(n)})`,
		`Iterator.unfold(1,fn(n){some((n,"bad"))})`, `Iterator.unfold(1,fn(){none()})`,
	} {
		got := compareChecked(t, "print(1);"+source)
		if len(got.Diagnostics) == 0 || got.Stdout != "" {
			t.Fatalf("unexpected execution of %s: %+v", source, got)
		}
		if got.Diagnostics[0].Kind != "type" {
			t.Errorf("%s: %v", source, got.Diagnostics)
		}
	}
}

func TestUnfoldModuleAcrossSubmissions(t *testing.T) {
	run := checkedPair(t, Case{Name: t.Name(), Entry: "main.mk", Modules: map[string]string{
		"seq.mk": `fn make(k:i64){Iterator.unfold(0,fn(n){some((k/(2-n),n+1))})}; {"make":make}`,
	}})
	init := run(Step{File: "main.mk", Source: `let it=import("seq.mk").make(6); it.take(2).collect()`})
	if init.Value == nil || init.Value.Inspect != "[3, 6]" {
		t.Fatal(init)
	}
	fail := run(Step{File: "main.mk", Source: `it.take(3).collect()`})
	if len(fail.Diagnostics) != 1 || !strings.Contains(fail.Diagnostics[0].Message, "division by zero") {
		t.Fatal(fail)
	}
	again := run(Step{File: "main.mk", Source: `it.take(1).collect()`})
	if again.Value == nil || again.Value.Inspect != "[3]" {
		t.Fatal(again)
	}
}
