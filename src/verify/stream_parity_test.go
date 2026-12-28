package verify_test

import (
	"errors"
	"io"
	"monkey-go/src/engine"
	"monkey-go/src/programio"
	"monkey-go/src/verify"
	"monkey-go/src/vm"
	"monkey-go/src/vmrepl"
	"strings"
	"testing"
)

type streamReader struct {
	io.Reader
	closeErr error
}

func (r streamReader) Close() error { return r.closeErr }

type brokenTail struct{}

func (brokenTail) Read([]byte) (int, error) { return 0, errors.New("read failed") }

func streamInput(t *testing.T, c verify.StreamContract) *programio.Lines {
	if c.Unavailable {
		return nil
	}
	var data strings.Builder
	for _, line := range c.Lines {
		data.WriteString(line + "\n")
	}
	var in io.Reader = strings.NewReader(data.String())
	switch c.End {
	case "io_error":
		in = io.MultiReader(in, brokenTail{})
	case "invalid_utf8":
		in = io.MultiReader(in, strings.NewReader("\xff\n"))
	}
	if c.CloseError {
		return programio.NewOwnedLines(t.Context(), streamReader{in, errors.New("close failed")})
	}
	if c.Owned {
		return programio.NewOwnedLines(t.Context(), io.NopCloser(in))
	}
	return programio.NewLines(in)
}

func streamParity(t *testing.T, src string, c verify.StreamContract, want string) {
	t.Helper()
	streamRuntime(t, src, func() *programio.Lines { return streamInput(t, c) }, want)
}

func streamRuntime(t *testing.T, src string, input func() *programio.Lines, want string) {
	t.Helper()
	interp := engine.NewSession(engine.Options{Typed: true, Stdin: input()})
	machine := vmrepl.NewSession(vm.Options{Stdin: input()})
	for name, r := range map[string]engine.Result{"interp": interp.Execute("stream.mk", src+";f()"), "vm": machine.Execute("stream.mk", src+";f()")} {
		switch want {
		case "true", "false":
			if len(r.Diagnostics) != 0 {
				t.Fatalf("%s: unexpected diagnostics: %v", name, r.Diagnostics)
			}
			if r.Value == nil || r.Value.Inspect() != want {
				t.Fatalf("%s: want %s, got %+v", name, want, r)
			}
		default:
			if len(r.Diagnostics) != 1 || !strings.Contains(r.Diagnostics[0].Message, want) {
				t.Fatalf("%s: want %s, got %+v", name, want, r)
			}
		}
	}
}

func TestStreamContractParity(t *testing.T) {
	lines := []string{"a", "bb"}
	input := verify.StreamContract{Lines: lines, End: "eof"}
	broken := verify.StreamContract{Lines: lines, End: "io_error"}
	closeErr := verify.StreamContract{Lines: lines, End: "eof", CloseError: true}
	both := verify.StreamContract{Lines: lines, End: "io_error", CloseError: true}
	for _, tc := range []struct {
		name          string
		c             verify.StreamContract
		body, outcome string
	}{
		{"composed", broken, `input_stream().map(fn(s){s.len()}).filter(fn(n){n>1}).take(1).collect()==ok([2])`, "true"},
		{"downstream", input, `let r=inputStream().collect();r.unwrapOr([""]).len()==2 && r.unwrapOr([""]).get(1)==some("bb")`, "true"},
		{"alias", input, `let s=inputStream();let a=s;s.next()==ok(some("a")) && a.collect()==ok(["bb"]) && s.next()==ok(none()) && a.collect()==err("stream_consumed")`, "true"},
		{"counter", input, `let s=inputStream().take(2);let a=s;s.next()==ok(some("a")) && a.next()==ok(some("bb")) && s.next()==ok(none())`, "true"},
		{"distinct", input, `let s=inputStream();let a=s.map(fn(x){x.len()});a.next()==ok(some(1)) && s.next()==err("stream_busy") && s.close().isOk() && a.next()==err("stream_consumed")`, "true"},
		{"reentry", input, `let s=inputStream();s.map(fn(x){s.next()==err("stream_busy") && s.close()==err("stream_busy")}).collect()==ok([true,true])`, "true"},
		{"lease", input, `let s=inputStream();let a=inputStream();s.next().isOk() && a.close()==err("stream_busy") && a.collect()==err("stream_busy") && s.close().isOk() && a.next()==ok(some("bb"))`, "true"},
		{"limit before filter", input, `let a=inputStream().take(1).filter(fn(x){false});a.next()==ok(none()) && inputStream().next()==ok(some("bb"))`, "true"},
		{"short circuit", input, `let s=inputStream();let a=true || s.close().isOk();let b=false && s.next().isOk();a && !b && s.next()==ok(some("a"))`, "true"},
		{"early ok", closeErr, `inputStream().use(fn(s){ok(1)})==err("close_error")`, "true"},
		{"explicit release", input, `let s=inputStream();s.use(fn(a){a.close();inputStream().next()})==ok(some("a")) && s.close().isOk()`, "true"},
		{"unicode", verify.StreamContract{Lines: []string{"", "日本"}, End: "eof"}, `inputStream().map(fn(x){x.len()}).collect()==ok([0,2])`, "true"},
		{"scope derived", input, `let s=inputStream();let r=s.use(fn(a){return a.map(fn(x){x.len()}).next()});r==ok(some(1)) && s.next()==err("stream_consumed") && inputStream().next()==ok(some("bb"))`, "true"},
		{"scope leased", input, `let s=inputStream();s.use(fn(a){inputStream().next()})==err("stream_busy") && s.next()==err("stream_consumed")`, "true"},
		{"nested scope", input, `inputStream().use(fn(a){a.use(fn(b){b.next()})})==err("stream_busy")`, "true"},
		{"scope selected", input, `let s=inputStream();s.next().isOk() && s.use(fn(a){a.next()})==ok(some("bb"))`, "true"},
		{"read failure", broken, `let s=inputStream().filter(fn(x){false});s.collect()==err("io_error") && s.next()==err("stream_consumed")`, "true"},
		{"invalid", verify.StreamContract{Lines: lines, End: "invalid_utf8"}, `inputStream().collect().errorValue()==some("invalid_utf8")`, "true"},
		{"denied", verify.StreamContract{End: "unknown", Unavailable: true}, `let s=inputStream();s.use(fn(a){let n=1/0;a.next()})==err("input_unavailable") && s.close().isOk()`, "true"},
		{"owned", verify.StreamContract{Lines: lines, End: "eof", Owned: true}, `inputStream().close().isOk() && inputStream().next()==err("io_error")`, "true"},
		{"cleanup", closeErr, `let s=inputStream();s.use(fn(a){a.next()})==err("close_error") && s.close()==err("close_error")`, "true"},
		{"last item", closeErr, `let s=inputStream().take(1);s.next()==err("close_error") && s.next()==err("stream_consumed")`, "true"},
		{"error precedence", both, `let s=inputStream();s.use(fn(a){a.collect()})==err("io_error") && s.close()==err("close_error")`, "true"},
		{"callback error", closeErr, `inputStream().use(fn(a)->Result<i64,String>{err("stop")})==err("stop")`, "true"},
		{"skipped callback", input, `inputStream().filter(fn(x){false}).map(fn(x){1/0}).collect().isOk()`, "true"},
		{"take zero", broken, `inputStream().map(fn(x){1/0}).take(0).collect().isOk()`, "true"},
		{"map fault", closeErr, `!inputStream().map(fn(x){1/0}).collect().isOk()`, "division by zero"},
		{"filter fault", input, `inputStream().filter(fn(x){1/(x.len()-2)>0}).collect().isOk()`, "division by zero"},
		{"use fault", closeErr, `!inputStream().use(fn(a){let n=1/0;a.next()}).isOk()`, "division by zero"},
		{"negative", input, `let s=inputStream().take(-1);true`, "nonnegative"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := "fn f()->Bool{" + tc.body + "}"
			q := streamQuery(t, src, tc.c)
			streamParity(t, src, tc.c, tc.outcome)
			want := verify.Verified
			if tc.outcome != "true" {
				want = verify.Failed
			}
			streamSolve(t, q, want)
		})
	}
}

func TestStreamBorrowedScannerRetry(t *testing.T) {
	const src = `fn f()->Bool {inputStream().next()==err("io_error") && inputStream().next()==err("io_error")}`
	c := verify.StreamContract{End: "io_error"}
	// Both readers match the same first failure. Only the overlong line
	// leaves a buffered token that a new cursor can return on the next Scan.
	streamParity(t, src, c, "true")
	oversize := strings.Repeat("a", programio.MaxLineBytes+1)
	streamRuntime(t, src, func() *programio.Lines { return programio.NewLines(strings.NewReader(oversize)) }, "false")
	streamSolve(t, streamQuery(t, src, c), verify.Failed)
}
