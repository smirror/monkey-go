package conformance

import (
	"context"
	"io"
	"monkey-go/src/engine"
	"monkey-go/src/programio"
	"strings"
	"testing"
)

func TestScopedStream(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{`let s=input_stream();(s.use(fn(x){return x.next()}),s.next(),input())`, "(Ok(Some(one)), Err(stream_consumed), Ok(Some(two)))"},
		{`input_stream().use(fn(x){for i in range(2){x.next();break};ok(42)});input()`, "Ok(Some(two))"},
		{`fn fail()->Result<Unit,String>{err("stop")};let r=input_stream().use(fn(x){let n=x.next()?;fail()?;ok(n)});(r,input())`, "(Err(stop), Ok(Some(two)))"},
		{`let s=input_stream();let a=s;let r=a.use(fn(x){x.map(fn(y){y.len()}).next()});(r,s.next(),input())`, "(Ok(Some(3)), Err(stream_consumed), Ok(Some(two)))"},
		{`let s=input_stream();let r=s.use(fn(x){ok((input("blocked"),input_stream().next(),x.use(fn(y){y.next()})))});(r,input())`, "(Ok((Err(stream_busy), Err(stream_busy), Err(stream_busy))), Ok(Some(one)))"},
		{`let s=input_stream();let a=s.map(fn(x){x.len()});(a.next(),s.use(fn(x){x.next()}),a.use(fn(x){x.next()}),input())`, "(Ok(Some(3)), Err(stream_busy), Ok(Some(3)), Ok(Some(three)))"},
		{`let s=input_stream();(s.use(fn(x){x.close();x.close()}),s.use(fn(x){x.next()}),input())`, "(Ok(()), Err(stream_consumed), Ok(Some(one)))"},
		{`fn first<T>(s:Stream<T>)->Result<Option<T>,String>{s.next()};let s=input_stream().map(fn(x){x.len()});(s.use(first),input())`, "(Ok(Some(3)), Ok(Some(two)))"},
		{`let s=input_stream();(s.use(fn(x){x.take(1).collect()}),s.close(),input())`, "(Ok([one]), Ok(()), Ok(Some(two)))"},
		{`let r=input_stream().use(fn(x){ok(x)});(r.andThen(fn(x){x.next()}),input())`, "(Err(stream_consumed), Ok(Some(one)))"},
		{`let s=input_stream();let other=s.map(fn(x){s.use(fn(y){y.next()})});(other.next(),other.close(),input())`, "(Ok(Some(Err(stream_busy))), Ok(()), Ok(Some(two)))"},
	} {
		in := "one\ntwo\nthree"
		got := checkedPair(t, Case{Name: t.Name(), Stdin: &in})(Step{File: "scope.mk", Source: tc.source})
		if len(got.Diagnostics) > 0 || got.Stdout != "" {
			t.Fatalf("%s: %+v", tc.source, got)
		}
		if got.Value == nil || got.Value.Inspect != tc.want {
			t.Fatalf("%s: got %+v, want %s", tc.source, got.Value, tc.want)
		}
	}
}

func TestScopedStreamDiagnostic(t *testing.T) {
	in := "one\ntwo"
	run := checkedPair(t, Case{Name: t.Name(), Stdin: &in})
	first := run(Step{File: "setup.mk", Source: "let s=input_stream()"})
	if len(first.Diagnostics) != 0 {
		t.Fatal(first.Diagnostics)
	}
	bad := run(Step{File: "use.mk", Source: `s.use(fn(x){x.next();print("once");ok(1/0)})`})
	if len(bad.Diagnostics) != 1 || bad.Stdout != "once\n" {
		t.Fatal(bad)
	}
	if bad.Diagnostics[0].Message != "division by zero" {
		t.Fatal(bad.Diagnostics)
	}
	next := run(Step{File: "next.mk", Source: "(s.next(),input())"})
	if next.Value == nil || next.Value.Inspect != "(Err(stream_consumed), Ok(Some(two)))" {
		t.Fatal(next)
	}
}

func TestScopedStreamHostLimits(t *testing.T) {
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()
	for _, tc := range []struct {
		ctx       context.Context
		src, want string
	}{
		{cancelled, "private", "Err(cancelled)"},
		{t.Context(), strings.Repeat("a", programio.MaxLineBytes), "Err(io_error)"},
		{t.Context(), "\xff", "Err(invalid_utf8)"},
		{t.Context(), "", "Ok(None)"},
	} {
		for _, makeSession := range []Factory{checkedInterpreter, checkedVM} {
			lines := programio.NewOwnedLines(tc.ctx, io.NopCloser(strings.NewReader(tc.src)))
			checkScopedInput(t, makeSession, lines, tc.want)
		}
	}
}

func checkScopedInput(t *testing.T, factory Factory, lines *programio.Lines, want string) {
	t.Helper()
	session := factory(engine.Options{Stdin: lines})
	got := session.Execute("limits.mk", `input_stream().use(fn(x){x.next()})`)
	if got.Value == nil || got.Value.Inspect() != want {
		t.Fatalf("want %s, got %+v", want, got)
	}
	if lines.Busy() || lines.Close() != nil {
		t.Fatal("owner cleanup failed")
	}
}

func TestStreamUseTypes(t *testing.T) {
	for _, src := range []string{`use(input_stream(),fn(x){x.next()})`, `[1].iter().use(fn(x){ok(1)})`, `input_stream().use(fn(){ok(1)})`, `input_stream().use(fn(x){42})`, `input_stream().use(fn(x){err(4)})`} {
		got := compareChecked(t, "print(0);"+src)
		if len(got.Diagnostics) == 0 || got.Stdout != "" {
			t.Fatal(src, got)
		}
	}
	checkValue(t, `type Meter i64;method Meter.use(self)->Meter{self+1};Meter(41).use()`, "Meter(42)")
	checkValue(t, `fn use(n){n+1};use(41)`, "42")
}
