package conformance

import (
	"fmt"
	"monkey-go/src/engine"
	"runtime"
	"testing"
)

// Keep two pairs of readers alive in every session, varying only their
// dependency on the large local array and the number of populated arrays.
const captureProgram = `
fn make(n:i64){
    let mut payload=range(n).iter().collect()
    let length=payload.len()
    let mut calls=0
    let read=fn(){calls+=1;%[1]s}
    let count=fn(){(calls,%[1]s)};
    %[2]s
    (read,count)
}
let (read,count)=make(%[3]d)
let (other,check)=make(%[4]d);
(read(),read(),count(),check(),other(),check())
`

type captureCase struct {
	name, size, reset string
	first, second     int
}

var captureCases = []captureCase{
	{"empty", "payload.len()", "", 0, 0},
	{"length", "length", "", retentionElements, 0},
	{"shared", "payload.len()", "", retentionElements, 0},
	{"independent", "payload.len()", "", retentionElements, retentionElements},
	{"cleared", "payload.len()", "payload=[];", retentionElements, 0},
}

func (c captureCase) create(t testing.TB, backend string) func() Session {
	source := fmt.Sprintf(captureProgram, c.size, c.reset, c.first, c.second)
	want := fmt.Sprintf("(%[1]d, %[1]d, (2, %[1]d), (0, %[2]d), %[2]d, (1, %[2]d))", c.retained(), c.second)
	newSession := checkedInterpreter
	if backend == "vm" {
		newSession = checkedVM
	}
	return func() Session {
		session := newSession(engine.Options{})
		requirePerformanceResult(t, session.Execute("capture.mk", source), "TUPLE", want)
		return session
	}
}

func (c captureCase) retained() int {
	if c.reset != "" {
		return 0
	}
	return c.first
}

func TestEscapingClosuresAfterGC(t *testing.T) {
	for _, backend := range []string{"interp", "vm"} {
		for _, c := range captureCases {
			t.Run(backend+"/"+c.name, func(t *testing.T) {
				session := c.create(t, backend)()
				runtime.GC()
				got := session.Execute("later.mk", "(read(),count(),check())")
				want := fmt.Sprintf("(%[1]d, (3, %[1]d), (1, %[2]d))", c.retained(), c.second)
				requirePerformanceResult(t, got, "TUPLE", want)
			})
		}
	}
}

func BenchmarkEscapingClosures(b *testing.B) {
	for _, backend := range []string{"interp", "vm"} {
		for _, c := range captureCases {
			b.Run(backend+"/"+c.name, func(b *testing.B) {
				create := c.create(b, backend)
				b.ReportAllocs()
				for b.Loop() {
					create()
				}
				b.ReportMetric(liveHeapPerRoot(create, retentionRoots), "retained-B/session")
			})
		}
	}
}

func TestCheckedLocalCaptureScopes(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{`let x=33;macro get() quote {x};fn outer(x:i64){fn(){get()+x}};outer(9)()`, "42"},
		{`macro pair(y) quote {let x=10;fn(){x+unquote(y)}};fn outer(x:i64){pair(x)};outer(32)()`, "42"},
		{`fn outer(x:i64){fn go(n:i64)->i64{if n==0{x}else{1+go(n-1)}};let old=go;let x=42;old};outer(7)(35)`, "42"},
		{`fn outer(x:i64){fn(y:i64){fn(){x+y}}};outer(1)(41)()`, "42"},
		{`fn keep(lazy value:i64){fn(){value+value}};fn make(){let mut x=0;let read=keep(x+=1);fn(){read()}};let next=make();(next(),next())`, "(3, 7)"},
		{`fn make(){let mut fs:Array[fn()->i64]=[];for (x,y) in [(1,2),(4,6)]{let x=x+y;fs=fs.push(fn(){x})};fs};let readers=make();readers.map(fn(read){read()})`, "[3, 10]"},
		{`fn outer(x:i64){let mut y=12;let read=fn(){x+y};let step=fn(){y+=1};let y=100;fn(){step();read()}};let f=outer(29);(f(),f())`, "(42, 43)"},
		{`fn outer[T](value:T){fn(){value}};outer[i64](42)()`, "42"},
	} {
		checkValue(t, tc.source, tc.want)
	}
}
