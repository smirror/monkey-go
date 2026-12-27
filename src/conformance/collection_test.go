package conformance

import (
	"strings"
	"testing"
)

func TestCheckedCollectionMembers(t *testing.T) {
	for source, want := range map[string]string{
		`let a=[1,2,3];(a.first(),a.last(),a.rest(),a.reverse(),a)`:                                                                     "(Some(1), Some(3), [2, 3], [3, 2, 1], [1, 2, 3])",
		`let a:Array<i64>=[];(a.first(),a.last(),a.rest(),a.sort())`:                                                                    "(None, None, [], [])",
		`let mut n=0;let a=[3,1,2];let b=a.sort(fn(x,y){n+=1;x<y});(a,b,n>0)`:                                                           "([3, 1, 2], [1, 2, 3], true)",
		`[(2,"b"),(1,"x"),(2,"a")].sort(fn(x,y){x.get(0).unwrapOr(0)<y.get(0).unwrapOr(0)})`:                                            "[(1, x), (2, b), (2, a)]",
		`let s=" 日本aB🙂 ".trim(); (s.startsWith("日"),s.endsWith("🙂"),s.contains("a"),s.upper(),s.lower(),s.replace("本","猿").split("a"))`: "(true, true, true, 日本AB🙂, 日本ab🙂, [日猿, B🙂])",
		`let a=[1,2,3];let mut b=a[-2:];b[0]=7;(a,b,a[:],a[-999:999],a[8:-3])`:                                                          "([1, 2, 3], [7, 3], [1, 2, 3], [1, 2, 3], [])",
		`let mut n=0;fn bound(){n+=1};let s="🙂日本z"[bound():bound()];(n,s)`:                                                              "(2, 日)",
		`"a日本🙂z"[-4:-1]`: "日本🙂",
		`let r:Result<i64,String>=ok(21);r.andThen(fn(n){ok(n*2)}).orElse(fn(e){ok(1/0)})`:          "Ok(42)",
		`let r:Result<i64,String>=err("oops");r.andThen(fn(n){ok(1/0)}).orElse(fn(e){ok(e.len())})`: "Ok(4)",
		`fn identity<T>(x:T)->T{x};let f:fn(i64)->i64=identity; f`:                                  "fn(x){\nx\n}",
		`fn(lazy x:i64, mut y:i64){let n:i64=x;n+y}`:                                                "fn(lazy x,mut y){\nlet n = x;(n + y)\n}",
	} {
		t.Run(source, func(t *testing.T) { checkValue(t, source, want) })
	}
}

func TestCheckedOptionResultAndIteratorTerminals(t *testing.T) {
	checkValue(t, `let option=import("std:option");let a:Option<i64>=some(1).andThen(fn(x){none()});let b:Option<i64>=option.andThen(some(1),fn(x){none()});let c:Option<i64>=some(1).orElse(fn(){none()});let d:Option<i64>=option.orElse(some(1),fn(){none()});let e:Option<i64>=none().andThen(fn(x:i64){none()});let f:Option<i64>=option.andThen(none(),fn(x:i64){none()});let g:Option<i64>=none().orElse(fn(){none()});let h:Option<i64>=option.orElse(none(),fn(){none()});(a,b,c,d,e,f,g,h)`, `(None, None, Some(1), Some(1), None, None, None, None)`)
	checkValue(t, `let empty:Iterator<i64>=[].iter();let nonempty:Iterator<i64>=[1].iter();let seed:i64|String="seed";let a:i64|String=empty.fold(seed,fn(acc,n){42});let b:i64|String=nonempty.fold(seed,fn(acc,n){42});(a,b)`, `(seed, 42)`)
	folded := compareChecked(t, `let seed:i64|String="seed";let folded=[].iter().fold(seed,fn(acc,n){"narrow"});folded.len()`)
	if len(folded.Diagnostics) != 1 || !strings.Contains(folded.Diagnostics[0].Message, "len requires Array") {
		t.Fatalf("fold lost accumulator type in downstream checking: %+v", folded.Diagnostics)
	}
	checkValue(t, `let option=import("std:option");let result=import("std:result");let seq=import("std:seq");let search=import("std:search");let o:Option<i64>=some(20);let r:Result<i64,String>=ok(20);let bad:Result<i64,String>=err("bad");(o.map(fn(x){x+1}),option.map(o,fn(x){x+1}),o.andThen(fn(x){some(x*2)}),none().orElse(fn(){some(42)}),r.map(fn(x){x+1}),result.map(r,fn(x){x+1}),bad.mapErr(fn(e){e.len()}),result.mapErr(bad,fn(e){e.len()}),range(7).iter().fold(0,fn(a,x){a+x}),seq.fold(range(7).iter(),0,fn(a,x){a+x}),range(7).iter().find(fn(x){x==3}),search.find(range(7).iter(),fn(x){x==3}))`, `(Some(21), Some(21), Some(40), Some(42), Ok(21), Ok(21), Err(3), Err(3), 21, 21, Some(3), Some(3))`)
	checkValue(t, `let mut called=0;let present=some(1).orElse(fn(){called+=1;some(2)});let absent=none().andThen(fn(x:i64){called+=1;some(x)});(present,absent,called)`, `(Some(1), None, 0)`)
	checkValue(t, `let mut called=0;let absent:Option<i64>=none();let failed:Result<i64,String>=err("x");let success:Result<i64,String>=ok(1);let a=absent.map(fn(x){called+=1;x});let b=failed.map(fn(x){called+=1;x});let c=success.mapErr(fn(e){called+=1;e});(a,b,c,called)`, `(None, Err(x), Ok(1), 0)`)
	checkValue(t, `let search=import("std:search");let mut methodAnyCalls=0;let methodAny=range(10).iter().any(fn(x){methodAnyCalls+=1;x==2});let mut functionAnyCalls=0;let functionAny=search.any(range(10).iter(),fn(x){functionAnyCalls+=1;x==2});let mut methodAllCalls=0;let methodAll=range(10).iter().all(fn(x){methodAllCalls+=1;x<2});let mut functionAllCalls=0;let functionAll=search.all(range(10).iter(),fn(x){functionAllCalls+=1;x<2});(methodAny,functionAny,methodAnyCalls,functionAnyCalls,methodAll,functionAll,methodAllCalls,functionAllCalls)`, `(true, true, 3, 3, false, false, 3, 3)`)
	for _, source := range []string{
		`some(1).andThen(fn(){some(2)})`,
		`some(1).orElse(fn(x){some(x)})`,
		`ok(1).mapErr(fn(){"wrong"})`,
		`range(2).iter().fold(0,fn(x){x})`,
		`range(2).iter().find(fn(x){x})`,
	} {
		got := compareChecked(t, source)
		if len(got.Diagnostics) == 0 {
			t.Fatalf("expected checked callback diagnostic: %s", source)
		}
	}
}

func TestCheckedPropagation(t *testing.T) {
	for source, want := range map[string]string{
		`fn f(x:Option<i64>)->Option<i64>{some(x?+1)};(f(some(41)),f(none()))`:                                                 "(Some(42), None)",
		`fn f(x:Option<Option<i64>>)->Option<i64>{some(x??)};(f(some(none())),f(some(some(42))))`:                              "(None, Some(42))",
		`fn f(x:Result<i64,String>)->Result<i64,String>{ok(x?+1)};(f(ok(41)),f(err("bad")))`:                                   "(Ok(42), Err(bad))",
		`fn f<T>(x:Option<T>)->Option<T>{some(x?)};f(some(42))`:                                                                "Some(42)",
		`fn f(x:Option<i64>)->Option<i64>{for i in range(3){let n=x?;if i==2{return some(n)}};some(1/0)};f(none())`:            "None",
		`let mut n=0;fn source()->Result<i64,String>{n+=1;err("bad")};fn f()->Result<i64,String>{ok(1+source()?+1/0)};(f(),n)`: "(Err(bad), 1)",
		`let x:Array<Option<i64>>=[some(1),none(),some(3)];x.map(fn(v)->Option<i64>{some(v?+1)})`:                              "[Some(2), None, Some(4)]",
		`fn f(x:Option<i64>)->Option<i64>{let mut a=[7];a[0]+=x?;a.get(0)};(f(none()),f(some(35)))`:                            "(None, Some(42))",
	} {
		t.Run(source, func(t *testing.T) { checkValue(t, source, want) })
	}
}

func TestCheckedCollectionErrorOrder(t *testing.T) {
	for _, source := range []string{
		`fn f(x:Option<i64>)->Option<i64>{some(1/0+x?)};f(none())`,
		`[1,2].sort(fn(x,y){x/0<y})`,
		`ok(21).andThen(fn(x){ok(x/0)})`,
		`fn endpoint(){print("later");1};[1,2][1/0:endpoint()]`,
	} {
		t.Run(source, func(t *testing.T) {
			got := compareChecked(t, source)
			if len(got.Diagnostics) != 1 || got.Stdout != "" {
				t.Fatalf("unexpected effects or failure: %+v", got)
			}
			if !strings.Contains(got.Diagnostics[0].Message, "division by zero") {
				t.Fatal(got.Diagnostics)
			}
		})
	}
}
func TestCheckedUnionMembers(t *testing.T) {
	for source, want := range map[string]string{
		`let r=if true{ok(1)}else{err("bad")};(r.isOk(),r.errorValue(),r.unwrapOr(0))`: "(true, None, 1)",
		`let v=if false{some(1)}else{none()};(v.isSome(),v.unwrapOr(42))`:              "(false, 42)",
		`let v=if true{some("yes")}else{err("bad")};v.unwrapOr("no")`:                  "yes",
	} {
		t.Run(source, func(t *testing.T) { checkValue(t, source, want) })
	}
}
