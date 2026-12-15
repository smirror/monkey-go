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
