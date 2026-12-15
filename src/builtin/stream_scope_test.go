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

func TestStreamUseClosePrecedence(t *testing.T) {
	failure := Err(stringValue("stop"))
	original := runtimeError("callback failed")
	for _, tc := range []struct {
		result object.Object
		want   string
	}{
		{Ok(intIndex(42)), "Err(close_error)"},
		{failure, "Err(stop)"},
		{original, original.Inspect()},
	} {
		src := &countedInput{Reader: strings.NewReader("unused"), err: errors.New("private")}
		lines := programio.NewOwnedLines(t.Context(), src)
		s := InputStream(lines)().(*Stream)
		callback := testCallback(func(...object.Object) object.Object { return tc.result })
		got := StreamUse(resolveTestCallback, s, callback)
		if got.Inspect() != tc.want {
			t.Fatalf("got %s, want %s", got.Inspect(), tc.want)
		}
		if tc.result == original && got != original {
			t.Fatal("replaced diagnostic")
		}
		assertValue(t, StreamClose(s), object.RESULT_OBJ, "Err(close_error)")
		assertValue(t, StreamUse(resolveTestCallback, s, callback), object.RESULT_OBJ, "Err(stream_consumed)")
		if lines.Busy() || src.closes != 1 {
			t.Fatal("leaked or repeated close")
		}
	}
}

func TestStreamUseCancelsAndReleases(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	src := &countedInput{Reader: strings.NewReader("first\nbuffered\n"), err: errors.New("hidden")}
	lines := programio.NewOwnedLines(ctx, src)
	s := InputStream(lines)().(*Stream)
	got := s.use(func(args ...object.Object) object.Object {
		assertValue(t, StreamNext(args[0]), object.RESULT_OBJ, "Ok(Some(first))")
		cancel()
		return StreamNext(args[0])
	})
	assertValue(t, got, object.RESULT_OBJ, "Err(cancelled)")
	assertValue(t, StreamClose(s), object.RESULT_OBJ, "Err(close_error)")
	if src.closes != 1 || lines.Busy() {
		t.Fatal("bad cleanup after cancellation")
	}
}

func TestStreamUseValidation(t *testing.T) {
	s := InputStream(programio.NewLines(strings.NewReader("ok")))()
	fn := testCallback(func(...object.Object) object.Object { return intIndex(4) })
	bad := InputStream(programio.NewLines(strings.NewReader("")))()
	wrong := testCallback(func(...object.Object) object.Object { return Err(intIndex(5)) })
	assertError(t, StreamUse(resolveTestCallback, bad, wrong), "use callback must return a String error")
	assertError(t, StreamUse(resolveTestCallback, s), "use requires a Stream and one callback")
	assertError(t, StreamUse(resolveTestCallback, intIndex(1), fn), "use requires Stream")
	assertError(t, StreamUse(resolveTestCallback, s, intIndex(1)), "invalid callback")
	assertValue(t, StreamNext(s), object.RESULT_OBJ, "Ok(Some(ok))")
	assertError(t, StreamUse(resolveTestCallback, s, fn), "use callback must return RESULT")
	assertValue(t, StreamNext(s), object.RESULT_OBJ, "Err(stream_consumed)")
	assertValue(t, StreamUse(resolveTestCallback, InputStream(nil)(), fn), object.RESULT_OBJ, "Err(input_unavailable)")
}

func TestStreamUseReadFailure(t *testing.T) {
	src := &countedInput{Reader: inputBrokenReader{}, err: errors.New("hidden")}
	s := InputStream(programio.NewOwnedLines(t.Context(), src))()
	result := StreamUse(resolveTestCallback, s, testCallback(StreamNext))
	assertValue(t, result, object.RESULT_OBJ, "Err(io_error)")
	assertValue(t, StreamClose(s), object.RESULT_OBJ, "Err(close_error)")
	if src.closes != 1 {
		t.Fatal(src.closes)
	}
}

func TestStreamUseRejectsReentry(t *testing.T) {
	lines := programio.NewLines(strings.NewReader("a\nb"))
	s := InputStream(lines)().(*Stream)
	got := s.use(func(...object.Object) object.Object {
		assertValue(t, s.use(nil), object.RESULT_OBJ, "Err(stream_busy)")
		return StreamNext(s)
	})
	assertValue(t, got, object.RESULT_OBJ, "Ok(Some(a))")
	assertValue(t, Input(lines, io.Discard)(), object.RESULT_OBJ, "Ok(Some(b))")
}
