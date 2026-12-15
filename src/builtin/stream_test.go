package builtin

import (
	"context"
	"errors"
	"io"
	"monkey-go/src/object"
	"monkey-go/src/programio"
	"strings"
	"testing"
)

type countedInput struct {
	io.Reader
	closes int
	err    error
}

func (r *countedInput) Close() error {
	r.closes++
	return r.err
}

func TestStreamBorrowAndOwnership(t *testing.T) {
	src := &countedInput{Reader: strings.NewReader("one\ntwo\nend")}
	lines := programio.NewLines(src)
	factory := InputStream(lines)
	s := factory().(*Stream)
	assertValue(t, s, "STREAM", "<Stream>")
	other := factory().(*Stream)
	mapped := Map(resolveTestCallback, s, testCallback(func(args ...object.Object) object.Object {
		assertValue(t, StreamClose(s), object.RESULT_OBJ, "Err(stream_busy)")
		assertValue(t, StreamNext(s), object.RESULT_OBJ, "Err(stream_busy)")
		return args[0]
	})).(*Stream)
	if lines.Busy() {
		t.Fatal("eager lease")
	}
	assertValue(t, StreamNext(mapped), object.RESULT_OBJ, "Ok(Some(one))")
	assertValue(t, StreamNext(s), object.RESULT_OBJ, "Err(stream_busy)")
	assertValue(t, other.Collect(), object.RESULT_OBJ, "Err(stream_busy)")
	assertValue(t, StreamClose(other), object.RESULT_OBJ, "Err(stream_busy)")
	assertValue(t, Input(lines, io.Discard)(), object.RESULT_OBJ, "Err(stream_busy)")
	assertValue(t, StreamClose(s), object.RESULT_OBJ, "Ok(())")
	assertValue(t, StreamNext(mapped), object.RESULT_OBJ, "Err(stream_consumed)")
	assertValue(t, other.Collect(), object.RESULT_OBJ, "Ok([two, end])")
	assertValue(t, StreamNext(other), object.RESULT_OBJ, "Ok(None)")
	assertValue(t, other.Collect(), object.RESULT_OBJ, "Err(stream_consumed)")
	if lines.Busy() || src.closes != 0 {
		t.Fatal("borrowed source leaked or closed")
	}
}

func TestStreamTakeCleanup(t *testing.T) {
	for _, count := range []int64{0, 1, 2, 5} {
		src := &countedInput{Reader: strings.NewReader("a\nb\nc")}
		lines := programio.NewOwnedLines(t.Context(), src)
		s := InputStream(lines)().(*Stream)
		calls := 0
		reject := testCallback(func(...object.Object) object.Object { calls++; return &object.Boolean{} })
		filtered := Filter(resolveTestCallback, s.Take(count), reject).(*Stream)
		assertValue(t, filtered.Collect(), object.RESULT_OBJ, "Ok([])")
		if calls != min(3, int(count)) || src.closes != 1 {
			t.Fatalf("calls=%d closes=%d", calls, src.closes)
		}
		assertValue(t, StreamClose(s), object.RESULT_OBJ, "Ok(())")
		if lines.Close() != nil || src.closes != 1 {
			t.Fatal("double close")
		}
	}
}

func TestStreamReadAndCloseFailures(t *testing.T) {
	for _, tc := range []struct {
		reader io.Reader
		want   string
	}{
		{strings.NewReader("ok\n"), "Err(close_error)"},
		{strings.NewReader("ok\n\xff\n"), "Err(invalid_utf8)"},
		{inputBrokenReader{}, "Err(io_error)"},
	} {
		src := &countedInput{Reader: tc.reader, err: errors.New("private")}
		s := InputStream(programio.NewOwnedLines(t.Context(), src))().(*Stream)
		assertValue(t, s.Collect(), object.RESULT_OBJ, tc.want)
		assertValue(t, StreamNext(s), object.RESULT_OBJ, "Err(stream_consumed)")
		assertValue(t, StreamClose(s), object.RESULT_OBJ, "Err(close_error)")
		if src.closes != 1 {
			t.Fatal("close count", src.closes)
		}
	}
}

func TestStreamCallbackFailure(t *testing.T) {
	src := &countedInput{Reader: strings.NewReader("ok\n"), err: errors.New("private")}
	s := InputStream(programio.NewOwnedLines(t.Context(), src))().(*Stream)
	original := runtimeError("callback failure")
	mapped := Map(resolveTestCallback, s, testCallback(func(...object.Object) object.Object { return original })).(*Stream)
	if mapped.Collect() != original || src.closes != 1 {
		t.Fatal("callback error lost or resource leaked")
	}
}

func TestStreamNextAndValidation(t *testing.T) {
	factory := InputStream(programio.NewLines(strings.NewReader("a\nb\n")))
	s := factory().(*Stream).Take(1)
	assertValue(t, StreamNext(s), object.RESULT_OBJ, "Ok(Some(a))")
	assertValue(t, StreamNext(s), object.RESULT_OBJ, "Ok(None)")
	assertValue(t, StreamNext(factory()), object.RESULT_OBJ, "Ok(Some(b))")
	assertValue(t, StreamNext(InputStream(nil)()), object.RESULT_OBJ, "Err(input_unavailable)")
	assertError(t, Map(resolveTestCallback, s, intIndex(1)), "invalid callback")
	assertError(t, StreamClose(intIndex(1)), "close requires Stream")
	assertError(t, StreamNext(intIndex(1)), "next requires Stream")
	assertError(t, factory(intIndex(1)), "input_stream requires no arguments")
}

func TestStreamCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	src := &countedInput{Reader: strings.NewReader("ok\nno\n")}
	lines := programio.NewOwnedLines(ctx, src)
	s := InputStream(lines)()
	assertValue(t, StreamNext(s), object.RESULT_OBJ, "Ok(Some(ok))")
	cancel()
	assertValue(t, StreamNext(s), object.RESULT_OBJ, "Err(cancelled)")
	if src.closes != 1 {
		t.Fatal("close count", src.closes)
	}
}
func TestStreamEmptyAndUnused(t *testing.T) {
	factory := InputStream(programio.NewLines(strings.NewReader("")))
	s := factory()
	assertValue(t, StreamNext(s), object.RESULT_OBJ, "Ok(None)")
	assertValue(t, StreamNext(s), object.RESULT_OBJ, "Ok(None)")
	src := &countedInput{Reader: inputBrokenReader{}}
	unused := InputStream(programio.NewOwnedLines(t.Context(), src))()
	assertValue(t, StreamClose(unused), object.RESULT_OBJ, "Ok(())")
	if src.closes != 1 {
		t.Fatal("unused source was not closed")
	}
}
