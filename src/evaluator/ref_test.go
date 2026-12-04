package evaluator

import "testing"

func TestDynamicReferenceCycleAndNestedAliases(t *testing.T){
	for _,tc:=range []struct{source,want string}{
		{"let r=ref(1); let a=r; write_ref(a,42); read_ref(r)","42"},
		{"let r=ref(1); write_ref(r,r); read_ref(r)==r","true"},
		{"let r=ref(1); write_ref(r,(r,)); r","Ref(<shared>)"},
		{"let r=ref(1); let a=[r]; write_ref(a[0],42); read_ref(r)","42"},
	}{
		t.Run(tc.source,func(t *testing.T){
			if got:=evalOperatorInput(t,tc.source).Inspect();got!=tc.want{t.Fatal(got)}
		})
	}
}
