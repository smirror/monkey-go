package conformance

import (
	"fmt"
	"strings"
	"testing"

	"monkey-go/src/object"
)

// Keep row count and consumed prefix independent. The callback plan is lazy;
// split and conversion are eager operations within the requested prefix.
func rowCosts(n int) []performanceWorkload {
	var cases []performanceWorkload
	for _, limit := range []int{8, n} {
		for _, op := range []struct {
			name, stage, expr string
			want              int
		}{
			{"inline", "", `x+1`, limit * (limit + 1) / 2},
			{"split", "", `"alpha,10".split(",").len()`, 2 * limit},
			{"int", "", `int("10")`, 10 * limit},
			{"callback", `.map(fn(x){x+1})`, `x`, limit * (limit + 1) / 2},
		} {
			source := fmt.Sprintf(`let mut sum=0;for x in range(%d).iter()%s.take(%d){sum+=%s};sum`, n, op.stage, limit, op.expr)
			name := fmt.Sprintf("%s/%d/%d", op.name, n, limit)
			cases = append(cases, performanceWorkload{name, source, "INTEGER", fmt.Sprint(op.want)})
		}
	}
	return cases
}

func arrayCosts(n int) []performanceWorkload {
	var cases []performanceWorkload
	for _, op := range []struct {
		name, edit string
		sum        int
	}{
		{"with", `a[-1]=i`, (n-1)*(n-2)/2 + 127},
		{"push", `a=a.push(i)`, n*(n-1)/2 + 127*128/2},
	} {
		for _, alias := range []bool{false, true} {
			setup := `let mut a=[` + integerList(n) + `];`
			if alias {
				setup += `let old=a;`
			}
			setup += `for i in range(128){` + op.edit + `};`
			for _, read := range []struct {
				name, code string
				want       int
			}{
				{"ends", `let result=a.get(0).unwrapOr(-1)+a.get(-1).unwrapOr(-1);`, 127},
				{"all", `let mut result=0;for v in a{result+=v};`, op.sum},
			} {
				name := fmt.Sprintf("%s/%d/alias_%t/%s", op.name, n, alias, read.name)
				source, want := setup+read.code+`result`, read.want
				if alias {
					source += `+old.get(-1).unwrapOr(-1)`
					want += n - 1
				}
				cases = append(cases, performanceWorkload{name, source, "INTEGER", fmt.Sprint(want)})
			}
		}
	}
	return cases
}

func collectionCosts() []performanceWorkload {
	cases := append(rowCosts(30), rowCosts(300)...)
	cases = append(cases, arrayCosts(16)...)
	return append(cases, arrayCosts(1024)...)
}

func BenchmarkPipelineCollectionCosts(b *testing.B) {
	for _, w := range collectionCosts() {
		b.Run(w.name, func(b *testing.B) { benchmarkCollectionCost(b, w) })
	}
}

func benchmarkCollectionCost(b *testing.B, w performanceWorkload) {
	checked := checkPerformance(b, expandPerformance(b, parsePerformance(b, w.source)))
	lowered := lowerPerformance(b, checked)
	compiled := compilePerformance(b, checked)
	b.Run("interp", func(b *testing.B) {
		var value object.Object
		for b.Loop() {
			value = evalPerformance(lowered)
		}
		requirePerformanceValue(b, value, w.kind, w.want)
	})
	b.Run("vm", func(b *testing.B) {
		var value object.Object
		for b.Loop() {
			value = runPerformanceVM(b, compiled)
		}
		requirePerformanceValue(b, value, w.kind, w.want)
	})
}

func TestCollectionCosts(t *testing.T) {
	for _, w := range collectionCosts() {
		t.Run(w.name, func(t *testing.T) { checkValue(t, w.source, w.want) })
	}
}

func TestCollectionCallOrder(t *testing.T) {
	checkValue(t, `let mut n=0;let f=fn(x:i64){n=n*10+x; x};let a=[f(1)].push(f(2));(a,n)`, "([1, 2], 12)")
	checkValue(t, `let mut n=0;let a=[1,2,3].iter().map(fn(x){n=n*10+x;[x].push(x+1).len()}).take(2).collect();(a,n)`, "([2, 2], 12)")
	checkValue(t, `let a="水,,火,".split(",");(a.len(),a.get(2).unwrapOr(""))`, "(4, 火)")
	for _, source := range []string{`[1].push(int("bad"))`, `[1].map(fn(x){int("bad")})`} {
		got := compareChecked(t, source)
		if len(got.Diagnostics) != 1 || !strings.Contains(got.Diagnostics[0].Message, "invalid integer string") {
			t.Fatalf("%s: %+v", source, got)
		}
	}
}
