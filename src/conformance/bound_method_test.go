package conformance

import (
	"strings"
	"testing"
)

const pointMethods = `struct P{x:i64}
method P.add(self,n:i64){self.x+n}
method P.move(mut self,n:i64)->P{self.x+=n;self}
let mut p=P{x:40};`

func TestBoundMethodCapture(t *testing.T) {
	checkValue(t, pointMethods+`let f=p.move;let g=f;p.x=0;
        (f(2).x,g(3).x,p.x,f==g,f==p.move,p.move==p.move)`, "(42, 43, 0, true, false, false)")
	checkValue(t, pointMethods+`let mut trace=0;
        fn mark(x:i64){trace=10*trace+x;x}
        fn source(){P{x:mark(1)}}
        method P.combine(self,a:i64,b:i64){mark(4);self.x+a+b}
        let f=source().combine; let before=trace;
        (before,f(mark(2),mark(3)),trace,f(20,21),trace)`, "(1, 6, 1234, 42, 12344)")
	checkValue(t, pointMethods+`let callbacks=[p.add,p.add];p.x=1;
        callbacks.map(fn(f:fn(i64)->i64){f(2)})`, "[42, 42]")
	checkValue(t, pointMethods+`let mut fs:Array<fn(i64)->i64>=[];
        for n in [1,2] {p.x=n;fs=fs.push(p.add)}
        fs.map(fn(f:fn(i64)->i64){f(40)})`, "[41, 42]")
	checkValue(t, `struct A{get:fn()->i64}
        method A.value(self){self.get()}
        let mut n=1;let read=A{get:fn()->i64{n}}.value;n=42;read()`, "42")
}

func TestBoundMethodConditionalCapture(t *testing.T) {
	checkValue(t, pointMethods+`let mut i=0;let mut fs:Array<fn(i64)->i64>=[];
        while let Some(n)=[20,21].get(i) {
            p.x=n; fs=fs.push(p.add);i+=1
        }
        p.x=0;fs.map(fn(f:fn(i64)->i64){f(21)})`, "[41, 42]")
}

func TestBoundMethodDispatch(t *testing.T) {
	const reader = `interface Reader{read(self)->i64}
        struct P{x:i64};impl P:Reader{read(self){self.x}}`
	checkValue(t, reader+`fn select<T:Reader>(p:T)->fn()->i64{p.read}
        let mut p:dyn Reader=P{x:42};let f=p.read;p=P{x:9};
        (f(),select(p)(),select(P{x:1})())`, "(42, 9, 1)")
	checkValue(t, `interface Sized{len(self)->i64};impl String:Sized{}
        fn get<T:Sized>(p:T)->fn()->i64{p.len};let p:dyn Sized="abc";
        let f=p.len;(get("x")(),f())`, "(1, 3)")
	checkValue(t, `struct Box<T>{v:T}
        method<T> Box<T>.map<U>(self,f:fn(T)->U)->Box<U>{Box<U>{v:f(self.v)}}
        method<T> Box<T>.get(self)->T{self.v}
        fn capture<T>(b:Box<T>)->fn()->T{b.get}
        let b=Box{v:42};let map:fn(fn(i64)->String)->Box<String>=b.map;
        (capture(b)(),capture(map(fn(n){string(n)}))())`, "(42, 42)")
	checkValue(t, `struct self{y:i64};struct S{x:i64}
        method S.value(self){42}
        let f=S{x:0}.value;f()`, "42")
	checkValue(t, `type Id i64; method Id.raw(self){i64(self)}
        let raw=Id(42).raw;raw()`, "42")
}

func TestGenericBoundMethodValues(t *testing.T) {
	checkValue(t, `struct P{x:i64};method P.id<T>(self,x:T)->T{x}
		let p=P{x:1};let f=p.id;let alias=f;
		(f(42),f<String>("ok"),f==alias,f==p.id)`, "(42, ok, true, false)")
	checkValue(t, `struct Box<T>{v:T}
		method<T> Box<T>.map<U>(self,f:fn(T)->U)->Box<U>{Box<U>{v:f(self.v)}}
		let map=Box{v:42}.map;
		(map(fn(n){string(n)}).v,map(fn(n){n+1}).v)`, "(42, 43)")
	checkValue(t, `interface Read{read(self)->i64};struct P{x:i64}
		impl P:Read{read(self){self.x}}
		method P.apply<T:Read,U>(self,x:T,y:U)->Tuple<i64,U>{(x.read(),y)}
		let p=P{x:42};let apply=p.apply;
		(apply(p,1),apply(p,true))`, "((42, 1), (42, true))")
	checkValue(t, `struct P{x:i64};method P.id<U>(self,x:U)->U{x}
		struct U{v:i64};let f=P{x:0}.id;(f(42),f("ok"))`, "(42, ok)")
}

func TestBoundMethodPolymorphicCapture(t *testing.T) {
	checkValue(t, `struct Box<T>{v:T}
		method<T> Box<T>.pair<U>(self,x:U)->Tuple<T,U>{(self.v,x)}
		fn bind<T>(b:Box<T>)->fn<U>(U)->Tuple<T,U>{b.pair}
		let pair=bind(Box{v:42});(pair(2),pair(true))`, "((42, 2), (42, true))")
	checkValue(t, `struct P{x:i64};method P.id<T>(self,x:T)->T{x}
		fn use(f:fn<T>(T)->T){(f(42),f(true))}
		use(P{x:0}.id)`, "(42, true)")
}

func TestBoundMethodArgumentModes(t *testing.T) {
	checkValue(t, pointMethods+`struct Q{add:fn(lazy i64)->i64}
        let q=Q{add:fn(lazy n:i64){n+n}};let f=p.add;let g=q.add;let mut n=0;
        (f(n+=1),g(n+=1),n)`, "(41, 5, 3)")
	checkValue(t, pointMethods+`fn step(x:Option<i64>)->Option<i64> {
            let f=p.add;some(f(x?))
        }
        (step(none()),step(some(2)))`, "(None, Some(42))")
	checkValue(t, pointMethods+`method P.id<T>(self,x:T)->T{x}
        fn step(x:Option<i64>)->Option<i64> {
            let f=p.id;let fs=[p.add];some(fs.get(0)?(f<i64>(x?)))
        }
        (step(none()),step(some(2)))`, "(None, Some(42))")
	checkValue(t, pointMethods+`fn step(){let f=p.add;f(if true{return 42}else{0});0};step()`, "42")
	checkValue(t, pointMethods+`let bind=macro(x){x.add};let f=bind(p);p.x=0;f(2)`, "42")
	checkValue(t, pointMethods+`fn test(lazy cb:fn(i64)->i64){cb(1)+cb(1)}
        let mut n=0;fn make()->P{n+=1;P{x:n}}
        (test(make().add),n)`, "(5, 2)")
}

func TestBoundMethodModuleSession(t *testing.T) {
	run := checkedPair(t, Case{Name: t.Name(), Entry: "main.mk", Modules: map[string]string{
		"point.mk": pointMethods + `let f=p.add;{"P":P,"p":p,"add":f}`,
		"read.mk": `interface Reader{read(self)->i64}
			struct N{v:i64};impl N:Reader{read(self){self.v}}
			method N.readOther<T:Reader>(self,x:T)->i64{x.read()}
			let n=N{v:42};{"N":N,"n":n,"read":n.readOther}`,
		"box.mk": `struct Box<T>{v:T}
            method<T> Box<T>.get(self)->T{self.v}
            fn make<T>(v:T)->Box<T>{Box<T>{v:v}}
            {"Box":Box,"make":make}`,
	}})
	for _, step := range []struct{ source, want string }{
		{`let m=import("point.mk");let f=m.p.add;(m.add(2),f(1))`, "(42, 41)"},
		{`let p:m.P=m.p; let g=p.move; (g(2).x,f(2),m.add==m.add)`, "(42, 42, true)"},
		{`let b=import("box.mk");let read=b.make("ok").get;read()`, "ok"},
		{`let r=import("read.mk");let other=r.n.readOther;(r.read(r.n),other(r.n))`, "(42, 42)"},
		{`(read(),f(2))`, "(ok, 42)"},
	} {
		out := run(Step{File: "main.mk", Source: step.source})
		if out.Value == nil || out.Value.Inspect != step.want {
			t.Fatalf("%s: %+v", step.source, out)
		}
	}
}

func TestBoundMethodDiagnostics(t *testing.T) {
	for _, source := range []string{
		"let f=p.add; f(1,2)", "let f=p.add; f(true)", "let f=p.unknown",
		"let f=[1].get", "p.add=fn(x){x}", "let f=P.add", "add(p,2)",
		"struct Q{get:fn(lazy i64)->i64};let g=Q{get:fn(lazy x:i64){x}}.get;fn fn1(v:Option<i64>)->Option<i64>{some(g(v?))}",
	} {
		got := compareChecked(t, pointMethods+"print(1);"+source)
		if len(got.Diagnostics) == 0 || got.Stdout != "" {
			t.Fatal(source, got)
		}
	}
	for _, call := range []string{"p.div(0)", "let f=p.div;f(0)", "[0].map(p.div)"} {
		got := compareChecked(t, pointMethods+"method P.div(self,n:i64){self.x/n};"+call)
		if len(got.Diagnostics) != 1 || !strings.Contains(got.Diagnostics[0].Message, "division by zero") {
			t.Fatal(got)
		}
	}
}
