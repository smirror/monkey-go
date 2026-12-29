package verify_test

import (
	"monkey-go/src/engine"
	"monkey-go/src/verify"
	"monkey-go/src/vm"
	"monkey-go/src/vmrepl"
	"strings"
	"testing"
)

const numberedLetters = `let letters = ["a", "", "日本"].iter().flatMap(fn(word) { word.iter() })
let numbered = letters.enumerate()
let tags = ["first", "second"].iter()
numbered.zip(tags).collect() == [((0,"a"),"first"),((1,"日"),"second")] &&
numbered.collect() == [(0,"a"),(1,"日"),(2,"本")]`

var iteratorExamples = []struct{ name, body, want string }{
	{"filteredRange", `range(1000000).iter().filter(fn(x) { x > 10 }).take(3).collect() == [11,12,13]`, "true"},
	{"numberedLetters", numberedLetters, "true"},
	{"units", `"a雪🌱".iter().take(2).collect() == ["a","雪"]`, "true"},
	{"invalidByte", `"a` + "\xff" + `雪".iter().collect() == ["a","` + "\xff" + `","雪"]`, "true"},
	{"descending", `let r=range(5,-2,-2); r.iter().collect()==[5,3,1,-1]`, "true"},
	{"advanceOverflow", `range(9223372036854775806,9223372036854775807,2).iter().collect()==[9223372036854775806]`, "true"},
	{"replay", `let it=[1,2,3].iter().map(fn(x){x*2}); it.take(1).collect()==[2] && it.collect()==[2,4,6] && it.zip(it).collect()==[(2,2),(4,4),(6,6)]`, "true"},
	{"any", `[1,0].iter().map(fn(x){1/x}).any(fn(y){y==1})`, "true"},
	{"all", `![1,0].iter().all(fn(x){1/x==0})`, "true"},
	{"first", `[2,1,0].iter().find(fn(x){4/x>0})==some(2)`, "true"},
	{"miss", `[1,2].iter().find(fn(x){x>2})==none()`, "true"},
	{"empty", `let a:Array<i64>=[]; let it=a.iter().map(fn(x){1/x}); it.all(fn(x){false}) && !it.any(fn(x){true}) && it.fold(4,fn(a,b){a/b})==4`, "true"},
	{"filterBeforeMap", `[2,0,4].iter().filter(fn(x){x!=0}).map(fn(x){8/x}).enumerate().collect()==[(0,4),(1,2)]`, "true"},
	{"foldOrder", `[2,0,4].iter().filter(fn(x){x>0}).fold(1,fn(acc,n){10*acc+n})==124`, "true"},
	{"zipLeftEnd", `[1].iter().zip([0,2,0].iter().filter(fn(x){x>0}).map(fn(x){4/x})).collect()==[(1,2)]`, "true"},
	{"zipSkipRight", `[1].iter().zip([2,0].iter().map(fn(n){2/n})).collect()==[(1,1)]`, "true"},
	{"zipNoExtra", `[1,0].iter().map(fn(x){1/x}).zip([2].iter()).take(1).collect()==[(1,2)]`, "true"},
	{"zipStop", `[1,2,0].iter().map(fn(x){2/x}).zip([2].iter()).collect()==[(2,2)]`, "true"},
	{"nestedRange", `[0,1,2].iter().flatMap(fn(n){range(n).iter()}).collect()==[0,0,1]`, "true"},
	{"skipOuter", `[1,0].iter().flatMap(fn(x){[1/x].iter()}).take(1).collect()==[1]`, "true"},
	{"skipInner", `[1].iter().flatMap(fn(x){[x,0].iter().map(fn(y){x/y})}).take(1).collect()==[1]`, "true"},
	{"boundedUnfold", `Iterator.unfold(1,fn(n){some((n,n+1))}).take(2).collect()==[1,2]`, "true"},
	{"finiteUnfold", `Iterator.unfold(2,fn(n){if n==0 {none()} else {some((6/n,n-1))}}).collect()==[3,6]`, "true"},
	{"emptyUnfold", `Iterator<i64>.unfold(1,fn(n){none()}).collect().len()==0`, "true"},
	{"zeroUnfold", `Iterator.unfold(0,fn(n){some((1/n,n))}).take(0).collect().len()==0`, "true"},
	{"untouched", `let it=[0].iter().map(fn(x){1/x});true`, "true"},
	{"different", `range(3,5).iter().collect()==[4,3]`, "false"},
	{"anyFalse", `[1,2].iter().any(fn(n){n==0})`, "false"},
	{"eagerArray", `[1,1/0].iter().take(0).collect().len()==0`, "division by zero"},
	{"negative", `let it=[1].iter().take(-1);true`, "nonnegative"},
	{"zeroStep", `range(0,1,0).iter().take(0).collect().len()==0`, "step cannot be zero"},
	{"rejectedFilter", `[0].iter().filter(fn(n){1/n==1}).take(1).collect().len()==0`, "division by zero"},
	{"foldSeed", `range(0).iter().fold(1/0,fn(a,b){a+b})==0`, "division by zero"},
	{"foldOverflow", `[1,-1].iter().fold(9223372036854775807,fn(a,b){a+b})==9223372036854775807`, "overflow"},
	{"demandPredicate", `[1,0].iter().any(fn(x){1/x==0})`, "division by zero"},
	{"zipExtraLeft", `[1,0].iter().map(fn(x){1/x}).zip([2].iter()).collect()==[(1,2)]`, "division by zero"},
	{"zipRightBuild", `range(0).iter().zip([1/0].iter()).collect().len()==0`, "division by zero"},
	{"zipRightTail", `[1,2].iter().zip([1,0].iter().filter(fn(x){1/x==1})).collect()==[(1,1)]`, "division by zero"},
	{"flatMapBuild", `[0].iter().flatMap(fn(x){[1/x].iter().take(0)}).collect().len()==0`, "division by zero"},
	{"unfoldSeed", `Iterator.unfold(1/0,fn(n){some((n,n))}).take(0).collect().len()==0`, "division by zero"},
	{"unfoldNext", `Iterator.unfold(0,fn(n){some((n,1/n))}).take(1).collect()==[0]`, "division by zero"},
}

func TestIteratorParity(t *testing.T) {
	for _, tc := range iteratorExamples {
		t.Run(tc.name, func(t *testing.T) {
			source := `fn f(){` + tc.body + `}`
			q := build(t, source, verify.Options{Function: "f", Prove: true})
			program := source + `;f()`
			checkIteratorRuntime(t, engine.NewSession(engine.Options{Typed: true}).Execute("iter.mk", program), tc.want)
			checkIteratorRuntime(t, vmrepl.NewSession(vm.Options{}).Execute("iter.mk", program), tc.want)
			want := verify.Failed
			if tc.want == "true" {
				want = verify.Verified
			}
			t.Run("Z3", func(t *testing.T) { checkQuery(t, q, want) })
		})
	}
}

func checkIteratorRuntime(t *testing.T, r engine.Result, want string) {
	t.Helper()
	if want == "true" || want == "false" {
		if len(r.Diagnostics) != 0 {
			t.Fatal(r.Diagnostics)
		}
		if r.Value == nil || r.Value.Inspect() != want {
			t.Fatalf("got %v, want %s", r.Value, want)
		}
		return
	}
	if len(r.Diagnostics) == 0 || !strings.Contains(r.Diagnostics[0].Message, want) {
		t.Fatalf("got %v, want %s", r.Diagnostics, want)
	}
}

// A cutoff is a safety failure, even if the observed prefix satisfies the
// property. Some fixtures diverge at runtime and must only be translated.
var iteratorBounds = []struct {
	name, source string
	limit        int
	want         verify.Status
}{
	{"symbolicArray", `fn f(xs:Array<i64>){xs.iter().take(1).collect().first()==xs.first()}`, 1, verify.Verified},
	{"symbolicText", `fn f(s:String){s.iter().take(1).collect().first()==s.get(0)}`, 1, verify.Verified},
	{"immutableCapture", `fn f(x:i64){[x,0].iter().filter(fn(n){n==x}).map(fn(n){let y=n-x;y}).all(fn(y){y==0})}`, 2, verify.Verified},
	{"symbolicCount", `fn f(n:i64) -> Bool requires {n>=0 && n<=3} {range(100).iter().take(n).collect().len()==n}`, 3, verify.Verified},
	{"negativeCount", `fn f(n:i64){range(0).iter().take(n).collect().len()==0}`, 1, verify.Failed},
	{"symbolicZip", `fn f(flag:Bool){let it=[1,2].iter().filter(fn(x){flag || x==2}); [10,20].iter().zip(it).collect().len()==it.collect().len()}`, 2, verify.Verified},
	{"snapshot", `fn f(){let mut xs=[1];let it=xs.iter();xs[0]=2;it.collect()==[1]}`, 1, verify.Verified},
	{"identity", `fn f(){let it=[1].iter();let other=it;it==other && it!=[1].iter()}`, 1, verify.Verified},
	{"guardedFault", `fn f(x:i64){x==0 || [x,0].iter().map(fn(n){n/n}).find(fn(n){n==1})==some(1)}`, 2, verify.Verified},
	{"reachableFault", `fn f(x:i64){[x].iter().map(fn(n){n/n}).all(fn(n){n==1})}`, 1, verify.Failed},
	{"rangeCutoff", `fn f(){range(3).iter().collect()==[0,1]}`, 2, verify.Failed},
	{"arrayCutoff", `fn f(){[1,2,3].iter().all(fn(x){x<3})}`, 2, verify.Failed},
	{"textCutoff", `fn f(){"abc".iter().find(fn(x){x=="c"})==none()}`, 2, verify.Failed},
	{"filterCutoff", `fn f(){range(100).iter().filter(fn(n){n>10}).take(1).collect().len()==0}`, 2, verify.Failed},
	{"takeBeforeFilter", `fn f(){range(100).iter().take(2).filter(fn(n){n>10}).collect().len()==0}`, 2, verify.Verified},
	{"zipLeftCutoff", `fn f(){range(3).iter().zip([0,1].iter()).collect().len()==2}`, 2, verify.Failed},
	{"zipSkippedRightCutoff", `fn f(){[0,1].iter().zip(range(3).iter()).collect().len()==2}`, 2, verify.Verified},
	{"innerCutoff", `fn f(){[1,2].iter().flatMap(fn(n){range(3).iter()}).take(3).collect()==[0,1,0]}`, 2, verify.Failed},
	{"innerStops", `fn f(){[1,0].iter().flatMap(fn(n){range(3/n).iter()}).take(2).collect()==[0,1]}`, 2, verify.Verified},
	{"infiniteFilter", `fn f(){Iterator.unfold(0,fn(n){some((n,n))}).filter(fn(n){false}).take(1).collect().len()==0}`, 2, verify.Failed},
	{"infiniteShortCircuit", `fn f(){Iterator.unfold(0,fn(n){some((n,n))}).any(fn(n){n==0})}`, 1, verify.Verified},
	{"unfoldExact", `fn f(){Iterator.unfold(0,fn(n){if n==2 {none()} else {some((n,n+1))}}).collect()==[0,1]}`, 2, verify.Verified},
	{"unfoldCutoff", `fn f(){Iterator.unfold(0,fn(n){some((n,n+1))}).collect()==[0,1]}`, 2, verify.Failed},
	{"unfoldEndFault", `fn f(){Iterator.unfold(1,fn(n){let a=1/n;if n==0 {none()} else {some((a,n-1))}}).collect()==[1]}`, 1, verify.Failed},
	{"unfoldSkipEndFault", `fn f(){Iterator.unfold(1,fn(n){some((1/n,n-1))}).take(1).collect()==[1]}`, 1, verify.Verified},
}

func TestIteratorBounds(t *testing.T) {
	for _, tc := range iteratorBounds {
		t.Run(tc.name, func(t *testing.T) {
			q := build(t, tc.source, verify.Options{Function: "f", Prove: true, MaxLoopIterations: tc.limit})
			checkQuery(t, q, tc.want)
		})
	}
}

var iteratorUnsupported = []struct{ source, diagnostic string }{
	{`fn f(it:Iterator<i64>){it.collect()}`, "locally constructed"},
	{`fn f(it:Iterator<i64>){[0].iter().zip(it).collect()}`, "locally constructed"},
	{`fn f(it:Iterator<i64>){[it].iter().collect()}`, "value elements"},
	{`fn f(){[1].iter().take(i64("1")).collect()}`, "conversion"},
	{`fn f(){range(i64("1")).iter().collect()}`, "conversion"},
	{`fn f(){Iterator.unfold(i64("1"),fn(n){some((n,n))}).take(1).collect()}`, "conversion"},
	{`fn f(){let mut x=0;Iterator.unfold(1,fn(n){some((n,x))}).take(1).collect()}`, "captures a cell"},
	{`fn f(){[1].iter().flatMap(fn(x){print(x);[x].iter()}).collect()}`, "builtin"},
	{`fn f(){[1].iter().fold(0,fn(a,b){print(b);a})}`, "builtin"},
	{`fn f(g:fn(i64)->Bool){[1].iter().any(g)}`, "function literal"},
	{`fn f(g:fn(i64)->i64){[1].iter().map(g).take(0).collect()}`, "function literal"},
	{`fn f(){let mut x=0;[1].iter().map(fn(n){x+=1;n}).collect()}`, "captures a cell"},
	{`fn f(){let mut x=0;let it=[1].iter().map(fn(n){x});x=1;it.collect()}`, "captures a cell"},
	{`fn f(){[1].iter().filter(fn(x){print(x);true}).take(0).collect()}`, "builtin"},
	{`fn f(){[1].iter().map(fn(n){[n].iter()}).collect()}`, "value elements"},
	{`fn f(){input_stream().take(1).collect()}`, "Stream"},
	{`fn f(){range(1).iter()` + strings.Repeat(`.flatMap(fn(x){range(x).iter()})`, 3) + `.collect()}`, "expansion limit"},
}

func TestIteratorDiagnostics(t *testing.T) {
	for _, tc := range iteratorUnsupported {
		checked := engine.AnalyzeTypes("iterator.mk", tc.source)
		if len(checked.Diagnostics) != 0 {
			t.Fatal(tc.source, checked.Diagnostics)
		}
		_, err := verify.Build(checked, verify.Options{Function: "f", MaxLoopIterations: 16})
		if err == nil || !strings.Contains(err.Error(), tc.diagnostic) {
			t.Fatalf("%s: got %v, want %s", tc.source, err, tc.diagnostic)
		}
	}
}
