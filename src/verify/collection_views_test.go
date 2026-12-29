package verify_test

import (
	"monkey-go/src/engine"
	"monkey-go/src/verify"
	"strings"
	"testing"
)

func TestCollectionViews(t *testing.T) {
	for _, tc := range []struct {
		source string
		want   verify.Status
	}{
		{`fn f(a:Array<i64>){a.reverse().len()==a.len() && a.reverse().first()==a.last()}`, verify.Verified},
		{`fn f(){let a=[1,2,3];a.reverse()==[3,2,1] && a.first()==some(1)}`, verify.Verified},
		{`fn f(){[1,2].reverse()==[1,2]}`, verify.Failed},
		{`fn f(){[1/0].reverse().len()==1}`, verify.Failed},
		{`fn f(a:Array<i64>,i:i64){a[i:i].len()==0 && a[:]==a}`, verify.Verified},
		{`fn f(){let a=[1,2,3]; a[-2:]==[2,3] && a[-9223372036854775808:9223372036854775807]==a && a[2:1].len()==0}`, verify.Verified},
		{`fn f(){[1,2,3][:1]==[1,2]}`, verify.Failed},
		{`fn f(){[1,2,3][99:1/0].len()==0}`, verify.Failed},
		{`fn f(){"é猿💠"[-2:]=="猿💠" && "é"[:1]=="e" && "abc"[2:1]==""}`, verify.Verified},
		{`fn f(){"é💠"[:1]=="é💠"}`, verify.Failed},
		{`fn f(m:HashMap<Bool,i64>){m.keys().len()==m.len() && m.values().len()==m.entries().len() && m.len()<=2}`, verify.Verified},
		{`fn f(){let m={true:2,false:1,true:3};m.entries()==[(false,1),(true,3)] && m.keys()==[false,true] && m.values()==[1,3]}`, verify.Verified},
		{`fn f(){let m:HashMap<Bool,Option<i64>>={false:none()};m.len()==1 && m.values().first()==some(none()) && m.remove(false).entries().len()==0}`, verify.Verified},
		{`fn f(m:HashMap<Bool,i64>){m.len()==1}`, verify.Failed},
		{`type Flag Bool;fn f(){let m={Flag(true):2,Flag(false):1};m.keys()==[Flag(false),Flag(true)] && m.values()==[1,2]}`, verify.Verified},
	} {
		t.Run(tc.source, func(t *testing.T) {
			checkQuery(t, build(t, tc.source, verify.Options{Function: "f", Prove: true}), tc.want)
		})
	}
}

func TestCollectionModelDiagnostics(t *testing.T) {
	for _, tc := range []struct{ source, diagnostic string }{
		{`fn f(s:String){let a="` + strings.Repeat("a", 4000) + `";s.upper()}`, "case table expansion limit exceeded"},
		{`struct Box{m:HashMap<String,i64>};fn f(b:Box){b.m.keys()}`, "unsupported collection method keys"},
		{`struct Box{m:HashMap<i64,i64>};fn f(b:Box){b.m.len()}`, "unsupported collection method len"},
		{`fn f(i:Option<i64>)->Option<Array<i64>>{let a=[[1]][0][i?:];some([1])}`, "propagation in an indexed slice"},
		{`fn f(){"` + strings.Repeat("a", 100) + `".replace("a","` + strings.Repeat("b", 100) + `")}`, "expansion limit exceeded"},
	} {
		checked := engine.AnalyzeTypes("views.mk", tc.source)
		if len(checked.Diagnostics) != 0 {
			t.Fatal(tc.source, checked.Diagnostics)
		}
		_, err := verify.Build(checked, verify.Options{Function: "f"})
		if err == nil {
			t.Fatalf("unsupported program accepted: %s", tc.source)
		}
		if !strings.Contains(err.Error(), "views.mk:1:") || !strings.Contains(err.Error(), tc.diagnostic) {
			t.Fatalf("%s: got %v, want located %q", tc.source, err, tc.diagnostic)
		}
	}
}
