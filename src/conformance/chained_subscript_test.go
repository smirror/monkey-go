package conformance

import (
	"strings"
	"testing"
)

func TestChainedSubscripts(t *testing.T) {
	for _, tc := range []struct{ name, source, want string }{
		{"array", `let a=[[1,2]]; (a[0,1], a[0][1], (a[0])[-1])`, "(2, 2, 2)"},
		{"hash", `let mut h={"a":{"b":1}}; h["a"]["c"]=42; h["a","c"]`, "42"},
		{"mixed", `let a=[{"k":[42]}];(a[0]["k",0],a[0,"k"][0])`, "(42, 42)"},
		{"short circuit", `let mut n=0;let step=fn(){n+=1;0};let a=[[1]];(a[9][step()],n,a[0][step()],n)`, "(None, 0, 1, 1)"},
		{"missing key", `let h={"a":[42]}; h["missing"][1/0]`, "None"},
		{"update order", `let mut n=0;let mark=fn(v:i64){n=n*10+v;0};let mut a=[[40]];let old=a;a[mark(1)][mark(2)]+=mark(3)+2;(n,old,a)`, "(123, [[40]], [[42]])"},
		{"matrix", `let mut m=[1,2;3,4];m[1][0]=42;(m[1,0],m[1][0])`, "(42, 42)"},
		{"slice first", `let a=[[1],[42]];a[1:][0][0]`, "42"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkValue(t, tc.source, tc.want)
			checkValue(t, formatted(t, "index.mk", tc.source), tc.want)
		})
	}
}

func TestChainedSubscriptFailures(t *testing.T) {
	for _, tc := range []struct{ source, message string }{
		{`let mut a=[[0]];a[9][1/0]=1/0`, "array update index out of range"},
		{`let a=[[0]];a[0][true]`, "cannot assign Bool to i64"},
		{`let a=[0];a[0][:]`, "cannot slice"},
		{`let a=[[0]];a[:, :]`, "two-axis slice requires Matrix"},
		{`let m=[1;2];m[:,true:]`, "cannot assign Bool to i64"},
	} {
		got := compareChecked(t, tc.source)
		if len(got.Diagnostics) != 1 || !strings.Contains(got.Diagnostics[0].Message, tc.message) {
			t.Errorf("%s: %+v", tc.source, got)
		}
	}
}
