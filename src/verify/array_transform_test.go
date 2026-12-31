package verify_test

import (
	"monkey-go/src/diagnostic"
	"monkey-go/src/engine"
	"monkey-go/src/verify"
	"monkey-go/src/vm"
	"monkey-go/src/vmrepl"
	"strings"
	"testing"
)

// Each witness runs through both typed engines. A false result is distinct
// from a fault, and a fault must report the first expected diagnostic.
var transformCases = []struct{ name, source, run, want string }{
	{"map example", `fn f(){let a=[3,1,2];a.map(fn(x){x*2})==[6,2,4] && a==[3,1,2]}`, `f()`, "true"},
	{"filter example", `fn f(){let a=[3,1,2];a.filter(fn(x){x>1})==[3,2] && a==[3,1,2]}`, `f()`, "true"},
	{"conversion example", `fn f(){["10","20"].map(int)==[10,20]}`, `f()`, "true"},
	{"typed conversion", `fn f(){let read:fn(String)->i64=int;let a=["-10","+20"];a.map(read)==[-10,20]}`, `f()`, "true"},
	{"global conversion", `let read:fn(String)->f64=float;fn f(){["-0.25","1e2"].map(read)==[-0.25,100.0]}`, `f()`, "true"},
	{"conversion error", `fn f(){["2","oops","9223372036854775808"].map(int).len()==3}`, `f()`, "invalid integer string"},
	{"conversion overflow", `fn f(){["9223372036854775808","oops"].map(int).len()==2}`, `f()`, "overflow"},
	{"shadowed conversion", `fn int(x:i64){x+1};fn f(){[1,2].map(int)==[2,3]}`, `f()`, "true"},
	{"conversion range", `fn f(){let a:Array<u64>=[9223372036854775808];a.map(int).len()==1}`, `f()`, "overflow"},
	{"wrong float", `fn f(){[1,2].map(float)==[1.0,1.0]}`, `f()`, "false"},
	{"wrong string", `fn f(){[1,2].map(string)==["1","02"]}`, `f()`, "false"},
	{"tagged payload", `fn f(){let a:Array<Option<i64>>=[some(3),none()];a.map(fn(x)->Option<i64>{let n=x?;some(n*2)})==[some(6),none()]}`, `f()`, "true"},
	{"numeric conversions", `fn f(){[1,2].map(float).map(int)==[1,2]}`, `f()`, "true"},
	{"float example", `fn f(){[1,2].map(float)==[1.0,2.0]}`, `f()`, "true"},
	{"string example", `fn f(){[1,2].map(string)==["1","2"]}`, `f()`, "true"},
	{"wrong conversion", `fn f(){["10","20"].map(int)==[20,10]}`, `f()`, "false"},
	{"wrong text filter", `fn f(){["src/main.mk","docs/main.mk"].filter(fn(path){path.startsWith("src/")})==["docs/main.mk"]}`, `f()`, "false"},
	{"integer formatting", `fn f(){[-9223372036854775808,0,42].map(string)==["-9223372036854775808","0","42"]}`, `f()`, "true"},
	{"signed text", `fn f(s:String){s!="-0042" || [s].map(int)==[-42]}`, `f("-0042")`, "true"},
	{"nondigit", `fn f(s:String){s!="+4x" || [s].map(int).len()==1}`, `f("+4x")`, "invalid integer string"},
	{"sign alone", `fn f(s:String){s!="-" || [s].map(int).len()==1}`, `f("-")`, "invalid integer string"},
	{"unsigned input", `fn f(a:Array<String>){a!=["4"] || a.map(int).first()==some(4)}`, `f(["4"])`, "true"},
	{"bool formatting", `fn f(){[true,false].map(string)==["true","false"]}`, `f()`, "true"},
	{"string identity", `fn f(){["hi"].map(string)==["hi"]}`, `f()`, "true"},
	{"array to iterator", `fn f(){[2].map(fn(x){x+1}).iter().filter(fn(x){x>2}).collect()==[3]}`, `f()`, "true"},
	{"filter order", `fn f(){[3,1,3,2,1].filter(fn(x:i64)->Bool{x>1})==[3,3,2]}`, `f()`, "true"},
	{"wrong order", `fn f(){[3,1,2].filter(fn(x){x>1})==[2,3]}`, `f()`, "false"},
	{"paths", `fn f(){let a=["src/main.mk","main.mk","src/main.go"];a.filter(fn(s){s.startsWith("src/") && s.endsWith(".mk") && s.contains("main")})==["src/main.mk"]}`, `f()`, "true"},
	{"predicate and transform", `fn f(){[3,1,2].map(fn(x){x*2}).filter(fn(x){x>2}).reverse()==[4,6]}`, `f()`, "true"},
	{"typed capture", `fn f(n:i64){let k=n;[0,0].map(fn(x:i64)->i64{x+k})==[k,k]}`, `f(12)`, "true"},
	{"named capture", `fn f(n:i64){let k=n;fn keep(x:i64){x==k};let k=10;[n,k,n].filter(keep).first()==some(n)}`, `f(-1)`, "true"},
	{"generic declaration", `fn id<T>(x:T)->T{x};fn f(){[1,2].map(id)==[1,2]}`, `f()`, "true"},
	{"by name", `fn f(){[1,2].map(fn(lazy x:i64){x+x})==[2,4]}`, `f()`, "true"},
	{"empty unit", `fn f(){[1,2].map(fn(x){})==[(),()]}`, `f()`, "true"},
	{"unit", `fn f(){[1,2].map(fn(x){()})==[(),()]}`, `f()`, "true"},
	{"nested", `fn f(){[[1,2],[3]].map(fn(xs){xs.map(fn(x){x+1})})==[[2,3],[4]]}`, `f()`, "true"},
	{"none", `fn f(){[1,2].map(fn(x){none()})==[none(),none()]}`, `f()`, "true"},
	{"early return", `fn f(a:Array<i64>){a.map(fn(x:i64)->i64{if x==0{return 0};x/x}).len()==a.len()}`, `f([0,1])`, "true"},
	{"symbolic capture fault", `fn f(a:Array<i64>,k:i64){a.map(fn(x:i64){x+k}).size()==a.size()}`, `f([9223372036854775807],1)`, "overflow"},
	{"predicate helper", `fn large(x:i64,k:i64){x>k};fn f(a:Array<i64>,k:i64){a.filter(fn(x){large(x,k)}).first().unwrapOr(k)>=k}`, `f([1,2],1)`, "true"},
	{"options", `fn f(){let a=[1,0].map(fn(x)->Option<i64>{if x==0{return none()};some(8/x)});a.last()==some(none()) && a.first()==some(some(8))}`, `f()`, "true"},
	{"predicate on tags", `fn f(){let a:Array<Option<i64>>=[none(),some(2),none()];a.filter(fn(x){!x.isSome()}).len()==2}`, `f()`, "true"},
	{"empty conversion", `fn f(){let a:Array<String>=[];a.map(int).len()==0}`, `f()`, "true"},
	{"empty body not called", `fn f(){let a:Array<i64>=[];a.filter(fn(x){x/0>0}).map(fn(x){1/0}).len()==0}`, `f()`, "true"},
	{"empty after rejection", `fn f(){[1,2].filter(fn(x){x<0}).map(fn(x){1/0}).len()==0}`, `f()`, "true"},
	{"receiver before callback", `fn f(){[0,9223372036854775807+1].map(fn(x){1/x}).len()==2}`, `f()`, "overflow"},
	{"first map fault", `fn f(){[1,0,-1].map(fn(x){-9223372036854775808/x}).len()==3}`, `f()`, "division by zero"},
	{"first filter fault", `fn f(){[1,-1,0].filter(fn(x){-9223372036854775808/x<0}).len()==1}`, `f()`, "overflow"},
	{"discarded result", `fn f(){let unused=[1,2,3,4,5,6,7,8,9,0].filter(fn(x){1/x>0});true}`, `f()`, "division by zero"},
	{"dead path", `fn f(){true || [0].map(fn(x){1/x}).len()==1}`, `f()`, "true"},
	{"snapshots", `fn f(){let mut a=[3,2];let old=a;let mut b=a.map(fn(x){x*2});let c=a.filter(fn(x){true});a[0]=0;b[1]=1;old==[3,2] && a==[0,2] && b==[6,1] && c==[3,2]}`, `f()`, "true"},
	{"map identity", `fn f(a:Array<i64>){a.map(fn(x){x})==a}`, `f([2,1])`, "true"},
	{"keep all", `fn f(a:Array<i64>){a.filter(fn(x){true})==a}`, `f([1,0,2])`, "true"},
	{"keep none", `fn f(a:Array<i64>){a.filter(fn(x){false}).len()==0}`, `f([1,3])`, "true"},
	{"ordered ranks", `fn f(a:Array<i64>){a!=[3,-1,2,3] || a.filter(fn(x){x>0})==[3,2,3]}`, `f([3,-1,2,3])`, "true"},
	{"unbounded fault", `fn f(a:Array<i64>){a!=[1,2,3,4,5,6,7,8,9,0] || a.map(fn(x){1/x}).len()==a.len()}`, `f([1,2,3,4,5,6,7,8,9,0])`, "division by zero"},
	{"map length", `fn f(a:Array<i64>){a.map(fn(x){x>0}).len()==a.len()}`, `f([1,-2])`, "true"},
	{"map at index", `fn f(a:Array<i64>,i:i64,k:i64){let b=a.map(fn(x){x==k});b.get(i).unwrapOr(false)==(a.get(i)==some(k))}`, `f([3,5],-2,3)`, "true"},
	{"named predicate", `fn keep(x:i64){x>0};fn f(a:Array<i64>){let b=a.filter(keep);b.len()<=a.len() && b.first().unwrapOr(1)>0}`, `f([-1,3,2])`, "true"},
	{"chain", `fn f(a:Array<i64>){let b=a.filter(fn(x){x!=0}).map(fn(x){if x==0{1/0}else{x}});b.len()<=a.len()}`, `f([1,0,-2])`, "true"},
	{"map overflow", `fn f(a:Array<i64>){a.map(fn(x){x*2}).len()==a.len()}`, `f([1,9223372036854775807])`, "overflow"},
	{"predicate fault", `fn f(a:Array<i64>){a.filter(fn(x){1/x>0}).len()<=a.len()}`, `f([0])`, "division by zero"},
	{"wrong symbolic map", `fn f(a:Array<Bool>){a.map(fn(x){!x})==a}`, `f([true])`, "false"},
	{"wrong symbolic filter", `fn f(a:Array<Bool>){a.filter(fn(x){x}).len()==a.len()}`, `f([false])`, "false"},
}

func TestArrayTransform(t *testing.T) {
	for _, tc := range transformCases {
		t.Run(tc.name, func(t *testing.T) {
			q := build(t, tc.source, verify.Options{Function: "f", Prove: true, MaxLoopIterations: 1})
			program := tc.source + ";" + tc.run
			checkTransformRun(t, engine.NewSession(engine.Options{Typed: true}).Execute("transform.mk", program), tc.want)
			checkTransformRun(t, vmrepl.NewSession(vm.Options{}).Execute("transform.mk", program), tc.want)
			want := verify.Failed
			if tc.want == "true" {
				want = verify.Verified
			}
			checkQuery(t, q, want)
		})
	}
}

func checkTransformRun(t *testing.T, r engine.Result, want string) {
	t.Helper()
	if len(r.Diagnostics) > 0 {
		if want == "true" || want == "false" {
			t.Fatal(r.Diagnostics)
		}
		d := r.Diagnostics[0]
		if d.Kind != diagnostic.Runtime || !strings.Contains(d.Message, want) {
			t.Fatalf("got %v, want %s", d, want)
		}
		return
	}
	if r.Value == nil || r.Value.Inspect() != want {
		t.Fatalf("got %v, want %s", r.Value, want)
	}
}

var unsupportedTransforms = []struct{ source, reason string }{
	{`fn f(cb:fn(i64)->i64){[1].map(if true {cb} else {cb})}`, "unknown Array callback"},
	{`fn f(cb:fn(i64)->Bool){let a:Array<i64>=[];a.filter(cb)}`, "unknown Array callback"},
	{`fn f(){let mut n=0;[1].map(fn(x){n+=x;n})}`, "mutable Array callback capture"},
	{`fn f(){let a:Array<i64>=[];a.map(fn(x){print(x);x})}`, "builtin"},
	{`fn f(a:Array<i64>){a.map(fn(lazy x:i64){[1].map(fn(y){x+y})})}`, "immutable value captures"},
	{`fn f(a:Array<i64>){a.filter(fn(x){print(x);true})}`, "builtin"},
	{`fn f(a:Array<String>){a.map(float)}`, "symbolic String"},
	{`fn f(a:Array<f64>){a.map(string)}`, "floating-point formatting"},
	{`fn f(a:Array<Array<i64>>){a.map(fn(xs){xs.map(fn(x){x})})}`, "nested symbolic"},
	{`fn f(a:Array<Array<i64>>){a.map(fn(xs){xs.reverse()})}`, "element-dependent"},
	{`fn f(a:Iterator<i64>){a.filter(fn(x){x>0})}`, "expected a locally constructed Iterator or range"},
	{`fn f(a:Array<i64>){a.map(fn(x){[1].map(fn(y){print(y);x})})}`, "builtin"},
}

func TestArrayTransformDiagnostics(t *testing.T) {
	for _, tc := range unsupportedTransforms {
		t.Run(tc.source, func(t *testing.T) {
			checked := engine.AnalyzeTypes("transform.mk", tc.source)
			if len(checked.Diagnostics) > 0 {
				t.Fatal(checked.Diagnostics)
			}
			_, err := verify.Build(checked, verify.Options{Function: "f", MaxLoopIterations: 1})
			if err == nil || !strings.Contains(err.Error(), tc.reason) {
				t.Fatalf("got %v, want %q", err, tc.reason)
			}
		})
	}
}

// Effects are not a verifier assumption. Observe them only in the engines,
// then require a diagnostic from Build for the very same callback.
func TestArrayTransformStopAtFirstFault(t *testing.T) {
	for _, body := range []string{
		`[3,1,0,2].map(fn(x){trace=trace*10+x; 1/x})`,
		`[3,1,0,2].filter(fn(x){trace=trace*10+x; 1/x>0})`,
	} {
		program := `let mut trace=0; fn f(){` + body + `}`
		for _, run := range []func(string, string) engine.Result{
			engine.NewSession(engine.Options{Typed: true}).Execute,
			vmrepl.NewSession(vm.Options{}).Execute,
		} {
			checkTransformRun(t, run("trace.mk", program+`;f()`), "division by zero")
			checkTransformRun(t, run("after.mk", "trace"), "310")
		}
		checked := engine.AnalyzeTypes("trace.mk", program)
		_, err := verify.Build(checked, verify.Options{Function: "f", MaxLoopIterations: 1})
		if err == nil || !strings.Contains(err.Error(), "mutable Array callback capture") {
			t.Fatalf("unexpected result: %v", err)
		}
	}
}
