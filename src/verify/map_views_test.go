package verify_test

import (
	"fmt"
	"monkey-go/src/engine"
	"monkey-go/src/verify"
	"strings"
	"testing"
)

var mapViews = []struct {
	name, source, result string
}{
	{"integer order", `fn f(){let m={10:0,2:5,-3:8,2:9};m.len()==3 && m.keys()==[-3,2,10] && m.values()==[8,9,0] && m.entries()==[(-3,8),(2,9),(10,0)]}`, "true"},
	{"wide keys", `fn f(){let lo:u128=1;let hi:u128=18446744073709551616;{hi:2,lo:1}.entries()==[(lo,1),(hi,2)]}`, "true"},
	{"byte order", `fn f(){let m={"é":5,"aa":2,"":0,"a":1,"z":4,"é":3};m.keys()==["","a","aa","é","z","é"] && m.values()==[0,1,2,3,4,5]}`, "true"},
	{"defined integer", `type Key i64;fn f(){let m={Key(4):1,Key(-8):2};m.keys()==[Key(-8),Key(4)]}`, "true"},
	{"equal byte keys", `fn f(){let m={"a"+"b":1,"ab":2};m.len()==1 && m.entries()==[("ab",2)]}`, "true"},
	{"defined key", `type Key String;fn f(){let m={Key("ab"):1,Key("a"):2};m.entries()==[(Key("a"),2),(Key("ab"),1)]}`, "true"},
	{"empty", `fn f(){let m:HashMap<i64,i64>={};m.len()==0 && m.keys().len()==0 && m.values().len()==0 && m.entries().len()==0}`, "true"},
	{"snapshot", `fn f(){let mut m={"b":5};let old=m;m["a"]=1;m["b"]+=2;old.keys()==["b"] && m.entries()==[("a",1),("b",7)]}`, "true"},
	{"merge and remove", `fn f(){let a={3:7,-1:0};let b={3:8,1:2,-1:4}.remove(-1);let m=a.merge(b).remove(9);m.entries()==[(-1,0),(1,2),(3,8)] && m.remove(3).len()==2}`, "true"},
	{"stored none", `fn f(){let m:HashMap<String,Option<i64>>={"b":some(2)};let u=m.merge({"b":none()});u.len()==1 && u.values().first()==some(none())}`, "true"},
	{"loop", `fn f(){let mut m:HashMap<i64,i64>={};for i in range(3){m[i]=3-i};m.values()==[3,2,1]}`, "true"},
	{"not insertion order", `fn f(){{"z":1,"a":2}.values()==[1,2]}`, "false"},
	{"not first writer", `fn f(){{1:2,1:3}.entries()==[(1,2)]}`, "false"},
	{"not a prefix", `fn f(){{0:1,1:2,9223372036854775807:3}.keys()==[0,1]}`, "false"},
}

// Run the runtime and encoder coverage even when no solver is installed.
func TestFiniteMapViewsWithoutSolver(t *testing.T) {
	for _, tc := range mapViews {
		t.Run(tc.name, func(t *testing.T) {
			got := engine.NewSession(engine.Options{Typed: true}).Execute("views.mk", tc.source+";f()")
			if len(got.Diagnostics) != 0 || got.Value == nil {
				t.Fatalf("interpreter: %+v", got)
			}
			if got.Value.Inspect() != tc.result {
				t.Fatalf("interpreter: got %s, want %s", got.Value.Inspect(), tc.result)
			}
			build(t, tc.source, verify.Options{Function: "f", Prove: true, MaxLoopIterations: 3})
		})
	}
}

func TestFiniteMapViewsZ3(t *testing.T) {
	for _, tc := range mapViews {
		t.Run(tc.name, func(t *testing.T) {
			want := verify.Verified
			if tc.result == "false" {
				want = verify.Failed
			}
			q := build(t, tc.source, verify.Options{Function: "f", Prove: true, MaxLoopIterations: 3})
			checkQuery(t, q, want)
		})
	}
}

func TestSymbolicMapViews(t *testing.T) {
	for _, tc := range []struct {
		source string
		want   verify.Status
	}{
		{`fn f(i:i64,j:i64){let m={i:1,j:2};if i==j{m.len()==1 && m.values()==[2]}else{if i<j{m.entries()==[(i,1),(j,2)]}else{m.keys()==[j,i] && m.values()==[2,1]}}}`, verify.Verified},
		{`fn f(i:i64,j:i64){let mut m={i:1};m[j]=2;m.remove(i).len()==0}`, verify.Failed},
		{`fn f(i:i64,j:i64){let a={i:1};let b={j:2};i!=j || a.merge(b).entries()==[(i,2)]}`, verify.Verified},
		{`fn f(i:i64){let m={i:2,0:1};m.len()==2}`, verify.Failed},
		{`fn make(b:Bool){if b{{1:1}}else{{2:2}}};fn f(b:Bool){make(b).keys()==[1]}`, verify.Failed},
		{`type M HashMap<i64,i64>;fn f(b:Bool){let m=if b{M({1:2})}else{M({2:1})};underlying(m).len()==1}`, verify.Verified},
		{`fn f(a:String,b:String){let m={a:1,b:2};a==b || (m.keys().first()==some(a))==(m.values().first()==some(1))}`, verify.Verified},
		{`fn f(a:String,b:String){let m={a:1,b:2};(m.len()==1)==(a==b)}`, verify.Verified},
		{`fn f(a:String){let m={a:1,"":2};a=="" || m.entries()==[("",2),(a,1)]}`, verify.Verified},
		{`fn f(a:String){let m={a:1,"a":2};a!="aa" || m.values()==[1,2]}`, verify.Failed},
		{`fn f(a:String){let m={a:1,"ab":2};a!="aé" || m.keys()==["ab",a]}`, verify.Verified},
		{`fn f(a:String,b:String){{a:1,b:2}.keys()==[a,b]}`, verify.Failed},
		{`fn f(a:String,b:String){a!=b || {a:1,b:2}.entries()==[(b,2)]}`, verify.Verified},
		{`fn f(a:String){a!="same-prefix-z" || {a:1,"same-prefix-a":2}.values()==[1,2]}`, verify.Failed},
		{`fn f(){{1:1/0,1:2}.remove(1).len()==0}`, verify.Failed},
		{`fn f(){{"a":1}.merge({"a":1/0}).keys()==["a"]}`, verify.Failed},
	} {
		t.Run(tc.source, func(t *testing.T) {
			checkQuery(t, build(t, tc.source, verify.Options{Function: "f", Prove: true, MaxLoopIterations: 3}), tc.want)
		})
	}
}

func TestFiniteMapViewDefinitions(t *testing.T) {
	const source = `fn f(a:String,b:String){let m={a:1}.merge({b:2});m.keys().len()==m.len()}`
	q := build(t, source, verify.Options{Function: "f", Prove: true})
	// String parameters need no range constraints. Only the counterexample
	// assertion should remain; in particular, keys need not be distinct.
	if strings.Count(q.Script(), "(assert ") != 1 {
		t.Fatal(q.Script())
	}
}

func TestMapViewsRejectIncompleteSupport(t *testing.T) {
	var pairs []string
	for i := range 100 {
		pairs = append(pairs, fmt.Sprintf("%d:0", i))
	}
	for _, tc := range []struct{ source, diagnostic string }{
		{`struct Box{m:HashMap<String,i64>};fn f(b:Box){b.m.remove("a").merge({"b":1}).entries()}`, "no known finite"},
		{`struct Box{m:HashMap<i64,i64>};fn f(b:Box,n:HashMap<i64,i64>){n.merge(b.m).keys()}`, "no known finite"},
		{`struct Box{m:HashMap<i64,i64>};fn f(b:Box,n:HashMap<i64,i64>){b.m.merge(n).keys()}`, "no known finite"},
		{`struct Box{m:HashMap<i64,i64>};fn f(b:Box,n:HashMap<i64,i64>,c:Bool){let m=if c{n}else{b.m};m.len()}`, "no known finite"},
		{`struct Box{m:HashMap<u8,i64>};fn f(b:Box,i:u8){let mut n=b.m;n[i]=2;n.values()}`, "no known finite"},
		{`fn f(a:Option<HashMap<String,i64>>){match a{Option.Some(m)=>m.len(),Option.None=>0}}`, "no known finite"},
		{`fn f(){{` + strings.Join(pairs, ",") + `}.keys()}`, "expansion limit exceeded"},
	} {
		checked := engine.AnalyzeTypes("views.mk", tc.source)
		if len(checked.Diagnostics) != 0 {
			t.Fatal(tc.source, checked.Diagnostics)
		}
		_, err := verify.Build(checked, verify.Options{Function: "f", MaxLoopIterations: 3})
		if err == nil || !strings.Contains(err.Error(), tc.diagnostic) {
			t.Fatalf("%s: got %v, want %s", tc.source, err, tc.diagnostic)
		}
	}
}
