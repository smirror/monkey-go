package conformance

import (
	"strings"
	"testing"
)

func TestIteratorComposition(t *testing.T) {
	checkValue(t, `
        let mut seen=""
        let left=range(4).iter().map(fn(n){seen+="L";n})
        let right=range(2).iter().map(fn(n){seen+="R";n})
        let q=left.zip(right);
        (seen,q.take(1).collect(),seen,q.collect(),seen)
    `, "(, [(0, 0)], LR, [(0, 0), (1, 1)], LRLRLRL)")
	checkValue(t, `
        let mut trace=""
        fn source(){trace+="S";[0,1,2].iter()}
        fn mapper(){
            trace+="M"
            fn(n:i64){trace+="E";range(n).iter().map(fn(k){trace+="I";10*n+k})}
        }
        let xs=source().flatMap(mapper());
        (trace,xs.take(0).collect(),trace,xs.take(2).collect(),trace,xs.collect(),trace)
    `, "(SM, [], SM, [10, 20], SMEEIEI, [10, 20, 21], SMEEIEIEEIEII)")
	checkValue(t, `
        let mut count=0
        let infinite=Iterator.unfold(0,fn(n){count+=1;some((n,n+1))})
        let xs=[1,2].iter().flatMap(fn(x){infinite});
        (xs.take(3).collect(),count)
    `, "([0, 1, 2], 3)")
	checkValue(t, `
        let rows:Array<Array<i64>>=[[],[1,2],[],[3]]
        let xs=rows.iter().flatMap(fn(row){row.iter()}).enumerate()
        xs.zip("日本".iter()).collect()
    `, "[((0, 1), 日), ((1, 2), 本)]")
	checkValue(t, `
        let mut n=0
        let rhs=range(2).iter().map(fn(x){n+=1;x})
        for pair in range(1).iter().zip(rhs) {break}
        let empty=range(0).iter().zip(rhs).collect()
        n
    `, "1")
}

func TestIteratorCompositionDiagnostics(t *testing.T) {
	for _, source := range []string{
		`[0].iter().flatMap(fn(n){[1/n].iter()}).collect()`,
		`[0].iter().flatMap(fn(n){[1].iter().map(fn(x){x/n})}).collect()`,
		`[0].iter().map(fn(n){1/n}).zip([1].iter()).collect()`,
		`[1].iter().zip([0].iter().map(fn(n){1/n})).collect()`,
	} {
		got := compareChecked(t, source)
		if len(got.Diagnostics) != 1 || !strings.Contains(got.Diagnostics[0].Message, "division by zero") {
			t.Fatal(got)
		}
	}
	cycle := compareChecked(t, `let mut it=[1].iter();it=it.flatMap(fn(x){it.take(1)});it.collect()`)
	if len(cycle.Diagnostics) != 1 || !strings.Contains(cycle.Diagnostics[0].Message, "flatMap nesting limit exceeded") {
		t.Fatal(cycle)
	}
}

func TestIteratorCompositionAcrossSubmissions(t *testing.T) {
	run := checkedPair(t, Case{Name: t.Name(), Entry: "main.mk", Modules: map[string]string{
		"seq.mk": `fn make(k:i64){[k].iter().flatMap(fn(x){range(3).iter().map(fn(n){x/(2-n)})})};{"make":make}`,
	}})
	init := run(Step{File: "main.mk", Source: `let it=import("seq.mk").make(6).enumerate();it.take(2).collect()`})
	if init.Value == nil || init.Value.Inspect != "[(0, 3), (1, 6)]" {
		t.Fatal(init)
	}
	fail := run(Step{File: "main.mk", Source: `it.collect()`})
	if len(fail.Diagnostics) != 1 || !strings.Contains(fail.Diagnostics[0].Message, "division by zero") {
		t.Fatal(fail)
	}
	again := run(Step{File: "main.mk", Source: `it.zip("a".iter()).take(1).collect()`})
	if again.Value == nil || again.Value.Inspect != "[((0, 3), a)]" {
		t.Fatal(again)
	}
}
