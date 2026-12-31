package verify_test

import (
	"monkey-go/src/verify"
	"testing"
)

// Build every query and check the interpreter even when the optional solver
// is absent. Only solving the query requires Z3.
func TestDynamicTupleAndNestedLookupZ3(t *testing.T) {
	for _, tc := range []controlCase{
		{"tuple static absent", "fn f(){(1,true)[4]==none() && (1,true)[-3]==none()}", "f()", "true", 0, verify.Verified},
		{"tuple symbolic", "fn f(i:i64){let a=(1,true); a[i]==(if i==0 || i==(-2){1}else{if i==1 || i==(-1){true}else{none()}})}", "f(-1)", "true", 0, verify.Verified},
		{"tuple dynamic false", "fn f(i:i64){(1,2)[i]!=none()}", "f(2)", "false", 0, verify.Failed},
		{"tuple get dynamic", "fn f(i:i64){let a=(1,true); a.get(i).isSome()==(i>=(-2) && i<2)}", "f(-2)", "true", 0, verify.Verified},
		{"tuple get literal", "fn f(){let a=(1,true); a.get(-1).unwrapOr(false) && !a.get(2).isSome()}", "f()", "true", 0, verify.Verified},
		{"tuple stored None", "fn f(){let a=(none(),1); a.get(0).isSome() && a[0]==none() && !a.get(2).isSome()}", "f()", "true", 0, verify.Verified},
		{"jagged symbolic", "fn f(i:i64){let a=[[1,2],[3]]; a[i,1]==(if i==0||i==(-2){2}else{none()})}", "f(-2)", "true", 0, verify.Verified},
		{"nested map array", "fn f(k:i64){let a={1:[4,5]}; a[k,-1]==(if k==1{5}else{none()})}", "f(1)", "true", 0, verify.Verified},
		{"nested array matrix", "fn f(){let a=[[1,2;3,4],[5,6;7,8]]; a[-1,0,-1]==6 && a[2,0,0]==none()}", "f()", "true", 0, verify.Verified},
		{"missing array skips division", "fn f(){let a=[[1]]; a[2,1/0]==none()}", "f()", "true", 0, verify.Verified},
		{"present array evaluates division", "fn f(){let a=[[1]]; a[0,1/0]==none()}", "f()", "", 0, verify.Failed},
		{"middle miss skips final coordinate", "fn f(){let a=[[[7]]]; a[0,0,0]==7 && a[0,2,1/0]==none()}", "f()", "true", 0, verify.Verified},
		{"missing map skips division", "fn f(){let a={1:[1]}; a[2,1/0]==none()}", "f()", "true", 0, verify.Verified},
		{"missing matrix row skips column", "fn f(){let a=[[1,2;]]; a[0,1,1/0]==none()}", "f()", "true", 0, verify.Verified},
		{"nested tuple constant", "fn f(){let a=([1],true); a[0,0]==1 && a[3,1/0]==none()}", "f()", "true", 0, verify.Verified},
		{"nested stored option", "fn f(){let a:Array<Array<Option<i64>>>=[[none(),some(1)]]; a[0,0]==none() && a[0,1]==some(1) && a[1,1]==none()}", "f()", "true", 0, verify.Verified},
		{"tuple length after exit", `fn g(x:Option<i64>)->Option<i64>{some((1,x?).len())};fn f(){g(none())==none() && g(some(3))==some(2)}`, "f()", "true", 0, verify.Verified},
	} {
		t.Run(tc.name, tc.check)
	}
}
