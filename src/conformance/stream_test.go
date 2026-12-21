package conformance

import (
	"bytes"
	"monkey-go/src/engine"
	"monkey-go/src/programio"
	"reflect"
	"strings"
	"testing"
)

func TestOneShotStream(t *testing.T) {
	for _, tc := range []struct{ source, data, want string }{
		{`let s=inputStream();(s.next(),input_stream().next(),s.close(),input())`, "one\ntwo", "(Ok(Some(one)), Err(stream_busy), Ok(()), Ok(Some(two)))"},
		{`let s=input_stream();(s.use(fn(lines){return lines.next()}),input())`, "one\ntwo", "(Ok(Some(one)), Ok(Some(two)))"},
		{`let s=input_stream();let a=s;(s.next(),a.next(),s.next(),a.next(),s.collect())`, "日\r\n\n", "(Ok(Some(日)), Ok(Some()), Ok(None), Ok(None), Err(stream_consumed))"},
		{`let s=input_stream();let a=s.map(fn(x){x.len()});(a.next(),s.next(),input("blocked"),a.collect(),input())`, "one\ntwo\n", "(Ok(Some(3)), Err(stream_busy), Err(stream_busy), Ok([3]), Ok(None))"},
		{`let s=input_stream();let a=s.filter(fn(x){true});(a.next(),s.close(),a.close(),a.next(),input())`, "one\ntwo\n", "(Ok(Some(one)), Ok(()), Ok(()), Err(stream_consumed), Ok(Some(two)))"},
		{`let mut n=0;let s=input_stream().map(fn(x){n+=1;x.len()}).filter(fn(i){i>1}).take(1);(n,s.next(),n,input(),s.next())`, "a\nab\nabc\n", "(0, Ok(Some(2)), 2, Ok(Some(abc)), Ok(None))"},
		{`let s=input_stream().map(fn(x){1/0}).take(0);(s.collect(),input())`, "unused", "(Ok([]), Ok(Some(unused)))"},
		{`let s=input_stream().take(1).filter(fn(x){false});(s.collect(),input())`, "skip\nrest", "(Ok([]), Ok(Some(rest)))"},
		{`input_stream().filter(fn(x){false}).collect()`, "first\n\xff\n", "Err(invalid_utf8)"},
		{`let s=input_stream();s.map(fn(x){(s.next(),s.close(),input_stream().next())}).collect()`, "x", "Ok([(Err(stream_busy), Err(stream_busy), Err(stream_busy))])"},
	} {
		t.Run(tc.source, func(t *testing.T) {
			for _, newSession := range []Factory{func(o engine.Options) Session { return engine.NewSession(o) }, checkedInterpreter, checkedVM} {
				var out bytes.Buffer
				session := newSession(engine.Options{Stdout: &out, Stdin: programio.NewLines(strings.NewReader(tc.data))})
				r := session.Execute("stream.mk", tc.source)
				if len(r.Diagnostics) != 0 {
					t.Fatal(r.Diagnostics)
				}
				if r.Value.Inspect() != tc.want || out.Len() != 0 {
					t.Fatalf("got %s, output %q, want %s", r.Value.Inspect(), out.String(), tc.want)
				}
			}
		})
	}
	checkValue(t, `input_stream().next()`, "Err(input_unavailable)")
	checkValue(t, `type Meter=i64;method Meter.next(self)->Meter{self+1};Meter(41).next()`, "Meter(42)")
}

func streamSubmissions(factory Factory) []Outcome {
	var out bytes.Buffer
	s := factory(engine.Options{Stdout: &out, Stdin: programio.NewLines(strings.NewReader("first\nsecond\nlast"))})
	var results []Outcome
	for _, source := range []string{
		`let s:Stream<String>=input_stream().map(fn(x){print(x);if(x=="second"){1/0};x});s.next()`,
		`s.collect()`, `(s.next(),input())`,
	} {
		results = append(results, snapshot(s.Execute("session.mk", source), out.String()))
		out.Reset()
	}
	return results
}

func TestPersistentStreamFailure(t *testing.T) {
	want, got := streamSubmissions(checkedInterpreter), streamSubmissions(checkedVM)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("interpreter %+v, VM %+v", want, got)
	}
	if got[0].Stdout != "first\n" || got[1].Stdout != "second\n" {
		t.Fatalf("effects %+v", got)
	}
	if len(got[1].Diagnostics) != 1 || got[1].Diagnostics[0].Message != "division by zero" {
		t.Fatal(got[1])
	}
	if got[2].Value == nil || got[2].Value.Inspect != "(Err(stream_consumed), Ok(Some(last)))" {
		t.Fatal(got[2])
	}
}
