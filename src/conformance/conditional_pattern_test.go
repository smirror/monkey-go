package conformance

import (
	"strings"
	"testing"
)

func TestConditionalPatternValues(t *testing.T) {
	checkValue(t, `let x=42; let mut n=0;
        fn step()->Option[i64]{n+=1;[21].get(n-1)}
        let a=if let Some(x)=step(){x}else{0};
        let b=if let Some(x)=step(){x}else{x};
        (a,b,n,x,if let Some(v)=some(1){v},if let Some(v)=step(){1/0})`, "(21, 42, 2, 42, (), ())")
	checkValue(t, `let x=[1][0]; if let None=x {0} else {x+1}`, "2")
	checkValue(t, `let mut calls=0;
        fn step()->Option[i64]{calls+=1;[21,22,23].get(calls-1)}
        let mut fs:Array[fn()->i64]=[];
        while let Option.Some(n)=step(){fs=fs.push(fn()->i64{n})}
        (calls,fs.map(fn(f:fn()->i64)->i64{f()}))`, "(4, [21, 22, 23])")
	checkValue(t, `struct Pair{a:i64,b:i64}
        let mut i=0; let mut n=0;
        while let Some(Pair{a:0,b})=[Pair{a:0,b:42},Pair{a:1,b:2}].get(i){n+=b;i+=1}
        (i,n)`, "(1, 42)")
	checkValue(t, `enum Chain { End, Link(i64, Chain) }
        let mut c=Chain.Link(10, Chain.Link(32, Chain.End)); let mut sum=0;
        while let Chain.Link(n, rest)=c {sum+=n; c=rest}
        sum`, "42")
}

func TestConditionalPatternControl(t *testing.T) {
	checkValue(t, `let mut i=0; let mut sum=0;
        outer: while let Some(x)=[5,1,3,9,6].get(i){
            i+=1; if let 1=x{continue outer} if let 9=x{break outer} sum+=x
        }
        (sum,i)`, "(8, 4)")
	checkValue(t, `let mut i=0; let mut y=0;
        outer: for k in range(5){
            while let Some(v)=if k==2{continue outer;}else{some(k)}{
                i+=1; if v==3{break outer}; y+=v;break
            }
        }
        (i,y)`, "(3, 1)")
	checkValue(t, `fn read(r:Result[Option[i64],String])->Result[i64,String] {
            while let Some(x)=r? {return ok(x)}
            ok(0)
        }
        (read(ok(some(42))),read(ok(none())),read(err("bad")))`, "(Ok(42), Ok(0), Err(bad))")
	checkValue(t, `fn step(r:Result[i64,String])->Result[i64,String] {
            if let Some(x)=some(1) {return ok(x+r?)}
            ok(0)
        }
        step(err("bad"))`, "Err(bad)")
}

func TestConditionalPatternExpansion(t *testing.T) {
	checkValue(t, `fn first[T](xs:Array[T],fallback:T)->T {
            while let Some(x)=xs.get(0){return x}
            fallback
        }
        (first([42],0),first(["y"],"n"))`, "(42, y)")
	checkValue(t, `let mut n=0;
        let m=macro(input,body){while let Some(n)=input {body;break}};
        m(some(9),n+=1);n`, "1")
}

func TestConditionalPatternDiagnostics(t *testing.T) {
	for _, source := range []string{
		"while let Some(x)=some(1/0) {break}",
		"while let Some(x)=some(1){if let 1=x {1/0};break}",
		"if let Some(x)=[1].get(1){x}else{1/0}",
	} {
		got := compareChecked(t, source)
		if len(got.Diagnostics) != 1 || !strings.Contains(got.Diagnostics[0].Message, "division by zero") {
			t.Fatal(got)
		}
	}
}

func TestElseIfEvaluationOrder(t *testing.T) {
	checkValue(t, `let mut calls = 0
        fn step() -> i64? { calls += 1; [2].get(calls-1) }
        fn choose(first:Bool) {
            if first { 1 } else if let Some(x) = step() { x }
            else if calls == 2 { 3 } else { 4 } + 10
        }
        (choose(true), choose(false), choose(false), choose(false), calls)`, "(11, 12, 13, 14, 3)")
}

func TestElseIfScope(t *testing.T) {
	checkValue(t, `let x = 42
        if let Some(x) = [1].get(3) { x } else if true { x } else { 0 }`, "42")
}

func TestElseIfLoopControl(t *testing.T) {
	checkValue(t, `fn select() {
            for i in [0,1,2] {
                if i == 0 { continue } else if i == 1 { return 42 } else { break }
            }
            0
        }
        select()`, "42")
}
