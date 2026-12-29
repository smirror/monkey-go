package verify_test

import (
	"monkey-go/src/diagnostic"
	"monkey-go/src/engine"
	"monkey-go/src/verify"
	"testing"
)

// Compare concrete checked execution with a proof (or counterexample) over
// all inputs to f. An empty runtime expectation means a runtime diagnostic.
type controlCase struct {
	name, source, call, runtime string
	bound                       int
	want                        verify.Status
}

func TestExpressionControlZ3(t *testing.T) {
	for _, tc := range []controlCase{
		{"nested initializer", `fn g(n:i64){let x=1+(if n>0 {return n;}else{1}); x}; fn f(n:i64){g(n)==(if n>0{n}else{2})}`, "f(7)", "true", 0, verify.Verified},
		{"nested return argument", `fn add(a:i64,b:i64){a+b}; fn g(c:Bool)->i64{return add(if c{return 8}else{1},if c{1/0}else{2})}; fn f(c:Bool){g(c)==(if c{8}else{3})}`, "f(true)", "true", 0, verify.Verified},
		{"wrong nested return", `fn f(c:Bool)->Bool{true && (if c{return false}else{true})}`, "f(true)", "false", 0, verify.Failed},
		{"fault before return", `fn f(c:Bool)->Bool{1/0==(if c{return true}else{1})}`, "f(true)", "", 0, verify.Failed},
		{"nested condition", `fn f(c:Bool)->Bool{if (if c{return true}else{false}){false}else{true}}`, "f(true)", "true", 0, verify.Verified},
		{"both branches return under propagation", `fn g(c:Bool)->Option<i64>{some((if c{return none()}else{return some(1)})?)};fn f(){g(true)==none() && g(false)==some(1)}`, "f()", "true", 0, verify.Verified},
		{"absent short circuit operand", `fn g(c:Bool)->Option<Bool>{some(c && none()?)}; fn f(){g(false)==some(false) && g(true)==none()}`, "f()", "true", 0, verify.Verified},
		{"no normal arithmetic result", `fn g(c:Bool)->i64{1+(if c{return 3}else{return 4})};fn f(){g(true)==3 && g(false)==4}`, "f()", "true", 0, verify.Verified},
		{"match guard option payload", `fn g(x:Option<i64>)->Option<i64>{match x{Some(n) if x?>0=>some(n),_=>none()}};fn f(){g(none())==none() && g(some(4))==some(4)}`, "f()", "true", 0, verify.Verified},
		{"option branch", `fn g(x:Option<i64>,c:Bool)->Option<i64>{if c {some(x?)}else{some(0)}}; fn f(x:Option<i64>,c:Bool){g(x,c)==(if c{x}else{some(0)})}`, "f(none(),false)", "true", 0, verify.Verified},
		{"option condition and explicit return", `fn g(x:Option<Bool>)->Option<i64>{if x?{return some(1)}; some(2)}; fn f(){g(none())==none() && g(some(false))==some(2) && g(some(true))==some(1)}`, "f()", "true", 0, verify.Verified},
		{"short circuit", `fn g(c:Bool,x:Option<Bool>)->Option<Bool>{some(c && x?)}; fn f(c:Bool,x:Option<Bool>){g(c,x)==(if c{x}else{some(false)})}`, "f(false,none())", "true", 0, verify.Verified},
		{"short circuit or", `fn g(x:Option<Bool>,y:Option<Bool>)->Option<Bool>{some(x? || y?)}; fn f(){g(some(true),none())==some(true) && g(some(false),none())==none() && g(none(),some(true))==none()}`, "f()", "true", 0, verify.Verified},
		{"selected RHS fault", `fn g(c:Bool)->Option<Bool>{some(c && some(1/0==1)?)}; fn f(c:Bool){g(c).isSome()}`, "f(true)", "", 0, verify.Failed},
		{"pure skipped faults before exit", `fn g(x:Option<Bool>)->Option<Bool>{some((true || 1/0==0) && x?)};fn f(){g(none())==none()}`, "f()", "true", 0, verify.Verified},
		{"first result failure", `fn g(a:Result<i64,i64>,b:Result<i64,i64>,c:Bool)->Result<i64,i64>{return ok(a?+(if c{return err(7)}else{b?}))}; fn f(){g(err(1),err(2),true)==err(1) && g(ok(1),err(2),true)==err(7) && g(ok(1),err(2),false)==err(2)}`, "f()", "true", 0, verify.Verified},
		{"callee boundary", `fn g(x:Option<i64>)->Option<i64>{if x?>0{return some(2)};none()};fn h(x:Option<i64>)->Option<i64>{some(g(x)?+3)};fn f(){h(some(1))==some(5) && h(none())==none() && h(some(0))==none()}`, "f()", "true", 0, verify.Verified},
		{"match guard", `fn g(c:Bool,x:Option<Bool>)->Option<i64>{match c{true if x?=>some(1),_=>some(2)}};fn f(){g(true,none())==none() && g(false,none())==some(2) && g(true,some(false))==some(2) && g(true,some(true))==some(1)}`, "f()", "true", 0, verify.Verified},
		{"ordered match", `fn g(x:Option<Bool>,y:Option<i64>)->Option<i64>{some(1+match x?{true=>{return some(9)},_=>y?})}; fn f(){g(some(true),none())==some(9) && g(none(),some(1))==none() && g(some(false),none())==none() && g(some(false),some(3))==some(4)}`, "f()", "true", 0, verify.Verified},
		{"match failure is not fallthrough", `fn g(x:Option<Bool>)->Option<i64>{match true{_ if x?=>some(1),_=>some(2)}};fn f(x:Option<Bool>){g(x).isSome()}`, "f(none())", "false", 0, verify.Failed},
		{"mutable RHS", `fn g(x:Option<i64>)->Option<i64>{let mut a=1; a=x?; some(a)};fn f(x:Option<i64>){g(x)==x}`, "f(none())", "true", 1, verify.Verified},
		{"invalid target before RHS", `fn g(x:Option<i64>)->Option<i64>{let mut a=[1]; a[2]=x?; some(1)};fn f(){g(none())==none()}`, "f()", "", 1, verify.Failed},
		{"nested break saves prior write", `fn f(){let mut n=0; for i in range(5){n=1+(if i==1{n=7;break}else{2})}; n==7}`, "f()", "true", 2, verify.Verified},
		{"nested continue", `fn f(){let mut n=0; outer: for i in range(3){while true{let v=1+(if i==1{continue outer}else{i});n+=v;break}}; n==4}`, "f()", "true", 3, verify.Verified},
		{"range failure avoids cutoff", `fn g(x:Option<i64>)->Option<i64>{for i in range(2){x?}; some(1)};fn f(){g(none())==none()}`, "f()", "true", 1, verify.Verified},
		{"range success owes cutoff", `fn g(x:Option<i64>)->Option<i64>{for i in range(2){x?}; some(1)};fn f(){g(some(1))==some(1)}`, "f()", "true", 1, verify.Failed},
		{"range arguments", `fn g(x:Option<i64>)->Option<i64>{for i in range(x?,1/0,0){return some(i)}; some(1)};fn f(){g(none())==none()}`, "f()", "true", 1, verify.Verified},
		{"array iterable", `fn g(x:Option<Array<i64>>)->Option<i64>{for i in x?{return some(i)};some(0)};fn f(){g(none())==none() && g(some([7,8]))==some(7)}`, "f()", "true", 1, verify.Verified},
		{"while let subject", `fn g(x:Option<Option<i64>>)->Option<i64>{while let Some(n)=x?{return some(n)};some(0)};fn f(){g(none())==none() && g(some(none()))==some(0) && g(some(some(4)))==some(4)}`, "f()", "true", 1, verify.Verified},
		{"short circuit skips state and signal", `fn f(){let mut n=0;for i in range(2){let x=i==1 && (if i==1{n+=3;continue}else{n=9;true});n+=1}; n==4}`, "f()", "true", 2, verify.Verified},
		{"loop header returns to outer target", `fn f(){let mut n=0;for i in range(3){while (if i==1{break}else{false}){n+=100};n+=1};n==1}`, "f()", "true", 2, verify.Verified},
		{"mutable initializer and destructuring", `fn g(x:Option<i64>)->Option<i64>{let mut n=x?;let (a,b)=(x?,n);n=a;some(n)};fn f(x:Option<i64>){g(x)==x}`, "f(some(3))", "true", 1, verify.Verified},
		{"array first error", `fn g(x:Result<i64,i64>,y:Result<i64,i64>)->Result<i64,i64>{let mut s=0; for v in [x,y]{s+=v?}; ok(s)};fn f(){g(err(7),err(8))==err(7) && g(ok(1),err(8))==err(8) && g(ok(1),ok(2))==ok(3)}`, "f()", "true", 2, verify.Verified},
		{"while final condition exits", `fn g(x:Option<Bool>)->Option<i64>{let mut n=0;while n==0 || x?{n+=1};some(n)};fn f(){g(none())==none() && g(some(false))==some(1)}`, "f()", "true", 1, verify.Verified},
		{"while body fault before exit", `fn g(x:Option<i64>)->Option<i64>{while true{let n=1/0;return some(x?+n)};none()};fn f(){g(none())==none()}`, "f()", "", 1, verify.Failed},
	} {
		t.Run(tc.name, tc.check)
	}
}

func (tc controlCase) check(t *testing.T) {
	q := build(t, tc.source, verify.Options{Function: "f", Prove: true, MaxLoopIterations: tc.bound})
	rt := engine.NewSession(engine.Options{Typed: true}).Execute("control.mk", tc.source+";"+tc.call)
	tc.checkRuntime(t, rt)
	checkQuery(t, q, tc.want)
}

func (tc controlCase) checkRuntime(t *testing.T, rt engine.Result) {
	t.Helper()
	if tc.runtime == "" {
		if len(rt.Diagnostics) == 0 || rt.Diagnostics[0].Kind != diagnostic.Runtime {
			t.Fatalf("expected runtime diagnostic, got %+v", rt.Diagnostics)
		}
		return
	}
	if len(rt.Diagnostics) != 0 || rt.Value == nil {
		t.Fatalf("interpreter: %+v; want %s", rt, tc.runtime)
	}
	if rt.Value.Inspect() != tc.runtime {
		t.Fatalf("interpreter: %s; want %s", rt.Value.Inspect(), tc.runtime)
	}
}

func TestExpressionControlPostcondition(t *testing.T) {
	const source = `
		fn choose(skip:Bool, x:Result<i64,i64>)->Result<i64,i64>{
			for i in range(2) {
				if skip || x? == 0 {return ok(0)}
			}
			ok(x?)
		}
		fn exact(skip:Bool, x:Result<i64,i64>, r:Result<i64,i64>){r==(if skip{ok(0)}else{x})}
		fn wrong(skip:Bool, x:Result<i64,i64>, r:Result<i64,i64>){r.isOk()}
	`
	for _, tc := range []struct {
		name string
		want verify.Status
	}{{"exact", verify.Verified}, {"wrong", verify.Failed}} {
		t.Run(tc.name, func(t *testing.T) {
			q := build(t, source, verify.Options{Function: "choose", Ensures: tc.name, MaxLoopIterations: 2})
			checkQuery(t, q, tc.want)
		})
	}
}
