package verify_test

import (
	"monkey-go/src/engine"
	"monkey-go/src/verify"
	"monkey-go/src/vm"
	"monkey-go/src/vmrepl"
	"strings"
	"testing"
)

var lookupParityCases = []struct {
	name, source, replay string
	want                 verify.Status
}{
	{"stored none is a hit", `fn f(i:i64){
			let t=(none(),42,true);
			t.get(i).isSome()==(t[i]!=none())
		}`, `f(-3)`, verify.Failed},
	{"tuple endpoints", `fn f(i:i64){
			let t=(7,false);
			t.get(i).isSome()==(i>=(-2) && i<t.len()) && t[-2]==7 &&
			t.get(-1)==some(false) && !t.get(2).isSome()
		}`, `f(-3) && f(-2) && f(1) && f(2)`, verify.Verified},
	{"computed tuple coordinate", `fn f(i:i64){
			let t=([1,2],[3]);
			t[i,-1]==[2,3][i]
		}`, `f(-2) && f(-1) && f(2)`, verify.Verified},
	{"literal tuple hit and miss", `fn f(){
			let t=([1,2],false);
			t[-2,0]==1 && t[0][1:]==[2] && t[2,0]==none()
		}`, `f()`, verify.Verified},
	{"map miss skips coordinate", `fn f(){
			let m={true:[8,9]}; m[true,-1]==9 && m[false,1/0]==none()
		}`, `f()`, verify.Verified},
	{"push and rest preserve option layers", `fn f(x:i64){
			let a:Array<Option<i64>>=[some(x)];
			let missing:Option<i64>=none();
			let b=a.push(missing).rest();
			a.first()==some(some(x)) && b.get(0)==some(none()) && b.rest().rest().len()==0
		}`, `f(5)`, verify.Verified},
}

// Build the symbolic query and replay representative inputs in both engines
// even when the optional solver isn't installed. For false claims the replay
// is a concrete counterexample, not just a different expected solver status.
func TestCollectionLookupParity(t *testing.T) {
	for _, tc := range lookupParityCases {
		t.Run(tc.name, func(t *testing.T) {
			q := build(t, tc.source, verify.Options{Function: "f", Prove: true})
			checkLookupReplay(t, tc.source+"; "+tc.replay, tc.want)
			t.Run("Z3", func(t *testing.T) { checkQuery(t, q, tc.want) })
		})
	}
}

func checkLookupReplay(t *testing.T, program string, want verify.Status) {
	t.Helper()
	interp := engine.NewSession(engine.Options{Typed: true}).Execute("lookup.mk", program)
	compiled := vmrepl.NewSession(vm.Options{}).Execute("lookup.mk", program)
	expected := "true"
	if want == verify.Failed {
		expected = "false"
	}
	for name, result := range map[string]engine.Result{"interpreter": interp, "VM": compiled} {
		if len(result.Diagnostics) != 0 {
			t.Fatalf("%s: %v", name, result.Diagnostics)
		}
		if result.Value == nil || result.Value.Inspect() != expected {
			t.Fatalf("%s: got %v, want %s", name, result.Value, expected)
		}
	}
}

// A miss guards runtime safety, but must not silently turn unsupported
// coordinate or slice-bound syntax into a proof.
func TestUnsupportedLookupOperands(t *testing.T) {
	for _, expr := range []string{
		`[[1]][2,i64.parse(s).unwrapOr(0)]`,
		`[[1]][2][i64.parse(s).unwrapOr(0):]`,
	} {
		checked := engine.AnalyzeTypes("lookup.mk", `fn f(s:String){`+expr+`==none()}`)
		if len(checked.Diagnostics) != 0 {
			t.Fatal(checked.Diagnostics)
		}
		_, err := verify.Build(checked, verify.Options{Function: "f", Prove: true})
		if err == nil || !strings.Contains(err.Error(), "symbolic numeric parse") {
			t.Errorf("%s: expected symbolic parse rejection, got %v", expr, err)
		}
	}
}
