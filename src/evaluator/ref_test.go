package evaluator

import "testing"

func TestDynamicReferenceCycleAndNestedAliases(t *testing.T){
	for _,tc:=range []struct{source,want string}{
		{"let r=ref(1); let a=r; a.write(42); r.read()","42"},
		{"let r=ref(1); r.write(r); r.read()==r","true"},
		{"let r=ref(1); r.write((r,)); r","Ref(<shared>)"},
		{"let r=ref(1); let a=[r]; a[0].write(42); r.read()","42"},
	}{
		t.Run(tc.source,func(t *testing.T){
			if got:=evalOperatorInput(t,tc.source).Inspect();got!=tc.want{t.Fatal(got)}
		})
	}
}
