package verify_test

import (
	"monkey-go/src/engine"
	"monkey-go/src/verify"
	"monkey-go/src/vm"
	"monkey-go/src/vmrepl"
	"strings"
	"testing"
)

const arrayDescending = `fn desc(x:i64,y:i64){return x>y};`
const arrayTieByKey = `fn f(){let a=[(2,"b"),(1,"x"),(2,"a")];
	let b=a.sort(fn(x,y){x.get(0).unwrapOr(0)<y.get(0).unwrapOr(0)});`

var arrayOrderCases = []struct {
	name, source, replay string
	want                 verify.Status
}{
	{"ascending copy", `fn f(){let a=[3,1,2];a.sort()==[1,2,3] && a==[3,1,2]}`, `f()`, verify.Verified},
	{"descending literal", `fn f(){[3,1,2].sort(fn(x,y){x>y})==[3,2,1]}`, `f()`, verify.Verified},
	{"descending named", arrayDescending + `fn f(){[3,1,2].sort(desc)==[3,2,1]}`, `f()`, verify.Verified},
	{"wrong direction", `fn f(){[3,1,2].sort()==[3,2,1]}`, `f()`, verify.Failed},
	{"duplicate keys", arrayTieByKey + `b==[(1,"x"),(2,"b"),(2,"a")]}`, `f()`, verify.Verified},
	{"unstable", arrayTieByKey + `b==[(1,"x"),(2,"a"),(2,"b")]}`, `f()`, verify.Failed},
	{"empty", `fn f(){let a:Array<i64>=[];a.sort()==a && a.sort(fn(x,y){x/0<y})==a}`, `f()`, verify.Verified},
	{"singleton", `fn f(){[1].sort(fn(x,y){x/0<y})==[1]}`, `f()`, verify.Verified},
	{"exhausted left", `fn f(){[1,4,5,2,6,7].sort(fn(x,y){if x==6 && y==1 {1/0<0}else{x<y}})==[1,2,4,5,6,7]}`, `f()`, verify.Verified},
	{"symbolic elements", `fn f(x:i64,y:i64){[x,y].sort()==if x<y {[x,y]}else{[y,x]}}`, `f(9,3)`, verify.Verified},
	{"exact mixed numbers", `fn f(){[9007199254740993,9007199254740992.0].sort()==[9007199254740992.0,9007199254740993]}`, `f()`, verify.Verified},
	{"UTF-8 bytes", `fn f(){["日","aé","a","A"].sort()==["A","a","aé","日"]}`, `f()`, verify.Verified},
	{"symbolic length", `fn f(a:Array<i64>){a.sort().len()==a.len()}`, `f([3,1,2])`, verify.Verified},
	{"any ordered pair", `fn f(a:Array<i64>,i:i64,j:i64){let b=a.sort(fn(x,y){x<y}); let before=i>=0 && i<j; if before && j<a.len(){b.get(i).unwrapOr(0)<=b.get(j).unwrapOr(0)}else{true}}`, `f([3,1,2],0,2)`, verify.Verified},
	{"symbolic descending", arrayDescending + `fn f(a:Array<i64>){let b=a.sort(desc);b.first().unwrapOr(0)>=b.last().unwrapOr(0)}`, `f([3,1,2])`, verify.Verified},
	{"reversed parameters", `fn f(a:Array<i64>){let b=a.sort(fn(x,y){y<x});b.first().unwrapOr(0)>=b.last().unwrapOr(0)}`, `f([1,2,3])`, verify.Verified},
	{"symbolic ties", `fn f(a:Array<i64>){a.sort(fn(x,y){false})==a}`, `f([3,1,2])`, verify.Verified},
	{"wrong symbolic length", `fn f(a:Array<i64>){a.sort().len()==0}`, `f([1])`, verify.Failed},
	{"symbolic permutation", `fn f(a:Array<i64>){if a==[3,1,2]{a.sort()==[1,2,3]}else{true}}`, `f([3,1,2])`, verify.Verified},
	{"symbolic duplicates", `fn f(a:Array<i64>){if a==[3,2,2,1]{a.sort().get(1)==some(2)}else{true}}`, `f([3,2,2,1])`, verify.Verified},
	{"not identity", `fn f(a:Array<i64>){a.sort()==a}`, `f([2,1])`, verify.Failed},
	{"symbolic strings", `fn f(a:Array<String>){a.sort().len()==a.len()}`, `f(["a","b"])`, verify.Verified},
	{"finite floats", `fn f(){[2.0,1.0,-0.0].sort()==[0.0,1.0,2.0]}`, `f()`, verify.Verified},
}

func TestArrayOrderParity(t *testing.T) {
	for _, tc := range arrayOrderCases {
		t.Run(tc.name, func(t *testing.T) {
			q := build(t, tc.source, verify.Options{Function: "f", Prove: true})
			checkLookupReplay(t, tc.source+"; "+tc.replay, tc.want)
			t.Run("Z3", func(t *testing.T) { checkQuery(t, q, tc.want) })
		})
	}
}

var arrayOrderFailures = []struct{ name, source, replay, message string }{
	{"symbolic receiver", `fn f(a:Array<i64>){a.push(1/0).sort().len()}`, `f([1])`, "division by zero"},
	{"receiver", `fn f(){[1/0].sort().len()}`, `f()`, "division by zero"},
	{"comparison", `fn f(){[3,1,2].sort(fn(x,y){x/0<y}).len()}`, `f()`, "division by zero"},
	{"final comparison", `fn bad(x:i64,y:i64){if x==2 && y==3 {1/0<0}else{x<y}};fn f(){[3,1,2].sort(bad)}`, `f()`, "division by zero"},
	{"symbolic overflow", `fn f(x:i64){[1,x].sort(fn(a,b){a+1<b})}`, `f(9223372036854775807)`, "overflow"},
}

func TestArrayOrderFailures(t *testing.T) {
	for _, tc := range arrayOrderFailures {
		t.Run(tc.name, func(t *testing.T) {
			q := build(t, tc.source, verify.Options{Function: "f"})
			program := tc.source + "; " + tc.replay
			interp := engine.NewSession(engine.Options{Typed: true}).Execute("order.mk", program)
			compiled := vmrepl.NewSession(vm.Options{}).Execute("order.mk", program)
			for name, r := range map[string]engine.Result{"interpreter": interp, "VM": compiled} {
				if len(r.Diagnostics) != 1 || !strings.Contains(r.Diagnostics[0].Message, tc.message) {
					t.Fatalf("%s: want %s, got %v", name, tc.message, r.Diagnostics)
				}
			}
			t.Run("Z3", func(t *testing.T) { checkQuery(t, q, verify.Failed) })
		})
	}
}

var arrayOrderUnsupported = []struct{ source, message string }{
	{`fn f(){[` + strings.Repeat("1,", 511) + `0].sort()}`, "array sort expansion limit exceeded"},
	{`struct Box{sort:fn()->i64};fn f(x:Box){x.sort()}`, "unsupported collection method sort"},
	{`fn f(a:Array<i64>,z:i64){a.sort(fn(x,y){z<y})}`, "direct numeric"},
	{`fn f(){let a:Array<i64>=[];a.sort(fn(lazy x:i64,y:i64){x<y})}`, "immutable eager"},
	{`fn f(a:Array<i64>){a.sort(fn(x,y){x/0<y})}`, "direct numeric"},
	{`fn f(a:Array<i64>){a.sort(fn(x,y){x<=y})}`, "direct numeric"},
	{`fn f(a:Array<i64>){a.sort(fn(x,y){x<x})}`, "direct numeric"},
	{`fn f(a:Array<i64>){a.sort(fn(x,y){let z=1/0;x<y})}`, "single total comparison"},
	{`fn f(a:Array<i64>,p:fn(i64,i64)->Bool){a.sort(p)}`, "immutable top-level comparator"},
	{`fn f(z:i64){[3,1,2,4].sort(fn(x,y){x+z<y})}`, "nonlocal"},
	{`fn f(){[1,2,3].sort(fn(x,y){print(x);x<y})}`, "builtin"},
}

func TestArrayOrderDiagnostics(t *testing.T) {
	for _, tc := range arrayOrderUnsupported {
		checked := engine.AnalyzeTypes("order.mk", tc.source)
		if len(checked.Diagnostics) != 0 {
			t.Fatal(tc.source, checked.Diagnostics)
		}
		_, err := verify.Build(checked, verify.Options{Function: "f"})
		if err == nil || !strings.Contains(err.Error(), tc.message) {
			t.Errorf("%s: want %q, got %v", tc.source, tc.message, err)
			continue
		}
		if !strings.Contains(err.Error(), "order.mk:1:") {
			t.Errorf("unlocated: %v", err)
		}
	}
}
