package verify_test

import (
	"monkey-go/src/engine"
	"monkey-go/src/verify"
	"strings"
	"testing"
)

func TestMacroControlZ3(t *testing.T) {
	for _, tc := range []controlCase{
		{"argument propagation", `macro pass(x){x};fn g(x:Option<i64>)->Option<i64>{some(pass(x?))};fn f(x:Option<i64>){g(x)==x}`, "f(none())", "true", 0, verify.Verified},
		{"macro return", `macro leave(){return true};fn f()->Bool{leave();false}`, "f()", "true", 0, verify.Verified},
		{"macro caller write", `macro set(x){x+=1};fn f(){let mut i=0;set(i);i==1}`, "f()", "true", 1, verify.Verified},
		{"export", `macro expose(name:ident,value){let name=value;name};fn f(x:i64){expose(saved,x);saved==x}`, "f(12)", "true", 0, verify.Verified},
		{"hygiene and duplication", `macro twice(x) quote{let n=99;unquote(x)+unquote(x)}; fn f(){let mut n=0;let v=twice(n+=1);n==2 && v==3}`, "f()", "true", 1, verify.Verified},
		{"macro exit skips fault", `macro get(x){let n=x?;return some(n)};fn g(v:Option<i64>)->Option<i64>{get(v);some(1/0)};fn f(v:Option<i64>){g(v)==v}`, "f(some(4))", "true", 0, verify.Verified},
		{"fault before macro exit", `macro get(x){let n=1/0;x?};fn g(v:Option<i64>)->Option<i64>{some(get(v))};fn f(){g(none())==none()}`, "f()", "", 0, verify.Failed},
		{"caller continue", `macro relay(x){for j in range(2){x}};fn f(){let mut n=0;outer:for i in range(2){relay(if i==0{continue outer});n+=1};n==1}`, "f()", "true", 2, verify.Verified},
		{"export after propagation", `macro expose(name:ident,x){let name=x?;name};fn g(v:Option<i64>)->Option<i64>{expose(saved,v);some(saved)};fn f(v:Option<i64>){g(v)==v}`, "f(none())", "true", 0, verify.Verified},
		{"export under literal condition", `macro expose(name:ident,x){let name=x;name};fn f(){if true{expose(saved,42)};saved==42}`, "f()", "true", 0, verify.Verified},
		{"export in coordinate", `macro expose(name:ident,x){let name=x;name};fn f(){let t:Tensor<i64>=[1,2;3,4];t[expose(i,1),i]==4}`, "f()", "true", 0, verify.Verified},
		{"macro target", `macro slot(a,x){a[x]};fn g(v:Option<i64>)->Option<i64>{let mut a=[1];slot(a,v?)+=4;a.get(0)};fn f(){g(none())==none() && g(some(0))==some(5)}`, "f()", "true", 1, verify.Verified},
		{"rank miss skips declaration", `macro expose(name:ident,x){let name=x;name};fn f(){let t:Tensor<i64>=[1,2;3,4];t[expose(i,1)];i==1}`, "f()", "", 0, verify.Failed},
		{"export to next coordinate", `macro expose(name:ident,x){let name=x;name};fn f(){[[[42]]][0,expose(i,0),i]==42}`, "f()", "true", 0, verify.Verified},
		{"range macro prefix", `macro steps(x){let n=x?;range(n)};fn g(v:Option<i64>)->Option<i64>{let mut n=0;for i in steps(v){n+=1};some(n)};fn f(){g(none())==none() && g(some(2))==some(2)}`, "f()", "true", 2, verify.Verified},
		{"nested range macro", `macro step(x){range(x,1/0)};macro walk(x){step(x?)};fn g(v:Option<i64>)->Option<i64>{for i in walk(v){return some(i)};some(7)};fn f(){g(none())==none()}`, "f()", "true", 1, verify.Verified},
		{"range macro prefix fault", `macro steps(x){let n=1/0;range(x?)};fn g(v:Option<i64>)->Option<i64>{for i in steps(v){return some(i)};some(7)};fn f(){g(none())==none()}`, "f()", "", 1, verify.Failed},
		{"range prefix exit keeps writes", `macro steps(n,c){n+=1;c;range(n+=10)};fn f(){let mut n=0;while true{for j in steps(n,if n==1{break}){n=9}};n==1}`, "f()", "true", 1, verify.Verified},
		{"never range bound", `fn g()->Option<i64>{for i in range(none()?,1/0){1/0};some(1)};fn f(){g()==none()}`, "f()", "true", 1, verify.Verified},
		{"never iterable", `fn g()->Option<i64>{for i in none()?{1/0};some(1)};fn f(){g()==none()}`, "f()", "true", 1, verify.Verified},
		{"macro false result", `macro leave(x){if x{return false}};fn f(c:Bool)->Bool{leave(c);true}`, "f(true)", "false", 0, verify.Failed},
	} {
		t.Run(tc.name, tc.check)
	}
}

func TestAssignmentControlZ3(t *testing.T) {
	for _, tc := range []controlCase{
		{"record path and snapshot", `struct Row{a:Array<i64>,tag:i64};fn g(x:Option<i64>)->Option<Bool>{let mut r=Row{a:[2,3],tag:4};let old=r;let v=(r.a[x?]+=5);some(v==8 && r.a==[2,8] && r.tag==4 && old.a==[2,3])};fn f(){g(none())==none() && g(some(-1))==some(true)}`, "f()", "true", 1, verify.Verified},
		{"record update skipped by break", `struct P{x:i64};fn f(){let mut a=[P{x:1}];for (i,stop) in [(0,true)]{a[i].x+=if stop{break}else{2}};a==[P{x:1}]}`, "f()", "true", 1, verify.Verified},
		{"assignment payload", `fn g(x:Option<i64>)->Option<i64>{let mut a=0;some((a=x?))};fn f(x:Option<i64>){g(x)==x}`, "f(some(3))", "true", 1, verify.Verified},
		{"mutation in nested branch", `fn f(n:i64){let mut i=n;let y=1+(if n>0{i=0}else{i=1});i==y-1}`, "f(7)", "true", 1, verify.Verified},
		{"left to right", `fn add(a:i64,b:i64){a*10+b};fn f(){let mut i=0;add(i+=1,i+=1)==12 && i==2}`, "f()", "true", 1, verify.Verified},
		{"captured old value", `fn f(){let mut n=3;let x=(n+=(n=4));x==7 && n==7}`, "f()", "true", 1, verify.Verified},
		{"guard fallthrough", `fn f(){let mut n=0;match true{false if (n+=9)>0=>false,_ if (n+=1)==2=>false,_=>n==1}}`, "f()", "true", 1, verify.Verified},
		{"condition commits on final test", `fn f(){let mut i=0;while let true=((i+=1)<3){continue};i==3}`, "f()", "true", 2, verify.Verified},
		{"short circuit assignment", `fn f(c:Bool){let mut a=0;c && ((a=1)==1);a==(if c{1}else{0})}`, "f(false)", "true", 1, verify.Verified},
		{"overflow before propagation", `fn g(v:Option<i64>)->Option<i64>{let mut a=9223372036854775807;some((a+=1)+v?)};fn f(){g(none())==none()}`, "f()", "", 1, verify.Failed},
		{"target before RHS", `fn g(x:Option<i64>)->Option<i64>{let mut a=[1];a[x?]=1/0;some(1)};fn f(){g(none())==none()}`, "f()", "true", 1, verify.Verified},
		{"never assignment index", `fn g()->Option<i64>{let mut a=[1];a[none()?]=1/0;some(9)};fn f(){g()==none()}`, "f()", "true", 1, verify.Verified},
		{"ordering nested stores", `fn g(x:Option<i64>)->Option<i64>{let mut a=0;some(1+(a=x?))};fn f(){g(none())==none() && g(some(2))==some(3)}`, "f()", "true", 1, verify.Verified},
		{"compound float", `fn f(){let mut x=0.5;(x+=1.5)==2.0 && x==2.0}`, "f()", "true", 1, verify.Verified},
		{"compound string", `fn f(){let mut s="a";(s+="b")=="ab" && s=="ab"}`, "f()", "true", 1, verify.Verified},
		{"guard commits on miss", `fn f(c:Bool){let mut n=0;match c{true if (n+=1)>1=>true,_=>n==0}}`, "f(true)", "false", 1, verify.Failed},
		{"store skipped on RHS exit", `fn f(){let mut a=[1,2];for i in range(1){a[0]+=(if i==0{a[1]=7;break}else{4})};a==[1,7]}`, "f()", "true", 1, verify.Verified},
		{"target returns", `fn f(c:Bool)->Bool{let mut a=[2];a[if c{return false}else{0}]=4;a==[4]}`, "f(true)", "false", 1, verify.Failed},
		{"captured root", `fn f(){let mut a=[1,2];let b=(a[0]+=(a[1]=4));a==[5,2] && b==5}`, "f()", "true", 1, verify.Verified},
		{"single evaluation", `fn f(){let mut n=0;let mut a=[[1,2]];a[n,n+=1]+=3;a==[[1,5]] && n==1}`, "f()", "true", 1, verify.Verified},
		{"target exits after write", `fn f(){let mut a=[2];let mut n=1;while true{a[if (n+=1)==2{break}else{0}]=1/0};a==[2] && n==2}`, "f()", "true", 1, verify.Verified},
		{"bad prefix before target exit", `fn g(x:Option<i64>)->Option<i64>{let mut a=[[2]];a[4,x?]=1;some(1)};fn f(){g(none())==none()}`, "f()", "", 1, verify.Failed},
		{"missing map entry before target exit", `fn g(x:Option<i64>)->Option<i64>{let mut a={1:[2]};a[3,x?]=1;some(1)};fn f(){g(none())==none()}`, "f()", "", 1, verify.Failed},
		{"map insert", `fn g(x:Option<i64>)->Option<i64>{let mut a={1:2};a[x?]=7;a.get(3)};fn f(){g(some(3))==some(7) && g(none())==none()}`, "f()", "true", 1, verify.Verified},
	} {
		t.Run(tc.name, tc.check)
	}
}

func TestCoordinateControlZ3(t *testing.T) {
	for _, tc := range []controlCase{
		{"symbolic prefix", `fn g(i:i64,x:Option<i64>)->Option<Bool>{some([[1]][i,x?]==none())};fn f(i:i64){g(i,none())==(if i==0 || i==(-1){none()}else{some(true)})}`, "f(2)", "true", 0, verify.Verified},
		{"prefix return skipped", `fn f(c:Bool)->Bool{[[1]][2,if c{return false}else{0}]==none()}`, "f(true)", "true", 0, verify.Verified},
		{"array exit taken", `fn f(c:Bool)->Bool{[[1]][0,if c{return false}else{0}]==1}`, "f(true)", "false", 0, verify.Failed},
		{"tuple map assignment", `fn f(){let mut i=0;let a=({1:[1]},false);a[0,3,i+=1];i==0 && a[0,1,i+=1]==none() && i==1}`, "f()", "true", 1, verify.Verified},
		{"matrix skipped column", `fn g(x:Option<i64>)->Option<Bool>{some([1,2;3,4][4,x?]==none())};fn f(){g(none())==some(true)}`, "f()", "true", 0, verify.Verified},
		{"tensor rank gate", `fn g(t:Tensor<i64>,x:Option<i64>)->Option<Bool>{some(t[x?]==none())};fn f(){g([1,2;3,4],none())==some(true) && g([1,2],none())==none()}`, "f()", "true", 0, verify.Verified},
		{"tensor miss skips store", `fn f(){let t:Tensor<i64>=[1,2;3,4];let mut n=0;t[(n+=1)];t[2,n+=1];n==0 && t[0,n+=1]==2 && n==1}`, "f()", "true", 1, verify.Verified},
		{"tensor wrong claim", `fn g(t:Tensor<i64>,x:Option<i64>)->Option<Bool>{some(t[0,x?]==none())};fn f(){g([1,2;3,4],none()).isSome()}`, "f()", "false", 0, verify.Failed},
		{"eager get", `fn g(x:Option<i64>)->Option<Bool>{let t:Tensor<i64>=[1,2;3,4];some(t.get(5,x?).isSome())};fn f(){g(none())==none()}`, "f()", "true", 0, verify.Verified},
		{"tensor update rank fault", `fn g(x:Option<i64>)->Option<i64>{let mut t:Tensor<i64>=[1,2;3,4];t[x?]=7;some(3)};fn f(){g(none())==none()}`, "f()", "", 1, verify.Failed},
		{"tensor update prefix fault", `fn g(x:Option<i64>)->Option<i64>{let mut t:Tensor<i64>=[1,2;3,4];t[4,x?]=7;some(3)};fn f(){g(none())==none()}`, "f()", "", 1, verify.Failed},
		{"tensor update selected exit", `fn g(x:Option<i64>)->Option<i64>{let mut t:Tensor<i64>=[1,2;3,4];t[0,x?]+=7;t.get(0,1)};fn f(){g(none())==none() && g(some(-1))==some(9)}`, "f()", "true", 1, verify.Verified},
		{"never coordinate", `fn g(i:i64)->Option<Bool>{some([[1]][i,none()?]==none())};fn f(){g(0)==none() && g(1)==some(true)}`, "f()", "true", 0, verify.Verified},
		{"tensor result before exit", `fn g(t:Tensor<i64>,i:Result<i64,i64>,j:Result<i64,i64>)->Result<Bool,i64>{ok(t[i?,j?]==none())};fn f(){g([1;2],err(7),err(9))==err(7) && g([1;2],ok(2),err(9))==ok(true) && g([1;2],ok(1),err(9))==err(9)}`, "f()", "true", 0, verify.Verified},
		{"matrix target skips RHS", `fn g(x:Option<i64>)->Option<i64>{let mut m=[1,2;3,4];m[0,x?]=1/0;some(0)};fn f(){g(none())==none()}`, "f()", "true", 1, verify.Verified},
		{"nested writes use original row", `fn f(){let mut m=[[1,2;3,4]];let mut n=0;m[0,n+=1,n]+=2;m==[[1,2;3,6]] && n==1}`, "f()", "true", 1, verify.Verified},
		{"never tensor target", `fn g()->Option<i64>{let mut t:Tensor<i64>=[2];t[none()?]=1/0;some(1)};fn f(){g()==none()}`, "f()", "true", 1, verify.Verified},
		{"never skips suffix", `fn g()->Option<i64>{[[1]][none()?,1/0];some(1)};fn f(){g()==none()}`, "f()", "true", 0, verify.Verified},
		{"never eager get", `fn g()->Option<i64>{let t:Tensor<i64>=[2];t.get(none()?);some(1)};fn f(){g()==none()}`, "f()", "true", 0, verify.Verified},
		{"never tensor coordinate", `fn g(t:Tensor<i64>)->Option<Bool>{some(t[none()?]==none())};fn f(){g([1])==none() && g([1;2])==some(true)}`, "f()", "true", 0, verify.Verified},
	} {
		t.Run(tc.name, tc.check)
	}
}

// Control-flow guards can skip runtime effects, but cannot make an unsupported
// operation verifiable. Require checked syntax and the intended diagnostic.
func TestRejectUnsupportedControlOperands(t *testing.T) {
	const call = "builtin, dynamic or local function call"
	for _, tc := range []struct {
		name, source, diagnostic string
		bound                    int
	}{
		{"unbounded while", `fn f(){while false{break}}`, "while requires explicit loop verification", 0},
		{"unbounded for", `fn f(){for i in range(0){break}}`, "for requires explicit loop verification", 0},
		{"mutable iteration", `fn f(){for mut i in range(1){i+=1}}`, "mutable iteration variable", 1},
		{"mutable pattern", `fn f(){for mut (x,y) in [(1,2)]{x+=y}}`, "mutable iteration pattern", 1},
		{"iterator", `fn f(){for i in [1].iter(){break}}`, "only Array and builtin range", 1},
		{"computed range", `fn f(c:Bool){for i in (if c{range(1)}else{range(2)}){break}}`, "only builtin range", 1},
		{"while test", `fn f(){while (if true{print(1);false}else{false}){break}}`, call, 1},
		{"range argument", `fn f(){for i in range(if true{print(1);1}else{2}){break}}`, call, 1},
		{"macro range prefix", `macro steps(){print(1);range(0)};fn f(){for i in steps(){break}}`, call, 1},
		{"array source", `fn f(){for i in (if true{print(1);[1]}else{[2]}){break}}`, call, 1},
		{"empty loop body", `fn f(){for i in range(0){print(i)}}`, call, 1},
		{"return under negation", `fn f()->Bool{return !(if true{print(1);true}else{false})}`, call, 0},
		{"short circuit", `fn f(){false && (if true{print(1);true}else{false})}`, call, 0},
		{"assignment value", `fn f(){let mut a=[1];a[0]=if true{print(1);2}else{3}}`, call, 1},
		{"array target", `fn f(){let mut a=[1];a[if true{print(1);0}else{0}]=2}`, call, 1},
		{"tensor target", `fn f(){let mut t:Tensor<i64>=[1,2];t[if true{print(1);0}else{0}]=2}`, call, 1},
		{"matrix column", `fn f(){[1;2][5,if true{print(1);0}else{0}]}`, call, 0},
		{"receiver", `fn f(){(if true{print(1);[1]}else{[2]})[0]}`, call, 0},
		{"eager get argument", `fn f(){[1;2].get(5,if true{print(1);0}else{0})}`, call, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := engine.AnalyzeTypes("control.mk", tc.source)
			if len(r.Diagnostics) != 0 {
				t.Fatal(r.Diagnostics)
			}
			_, err := verify.Build(r, verify.Options{Function: "f", MaxLoopIterations: tc.bound})
			if err == nil || !strings.Contains(err.Error(), tc.diagnostic) {
				t.Fatalf("got %v, want %q", err, tc.diagnostic)
			}
		})
	}
}
