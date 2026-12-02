package builtin

import (
	"bytes"
	"errors"
	"io"
	"monkey-go/src/object"
	"monkey-go/src/programio"
	"strings"
	"testing"
)

type inputBrokenReader struct{}

func (inputBrokenReader) Read([]byte) (int, error) { return 0, errors.New("private failure") }

type inputBrokenWriter struct{}

func (inputBrokenWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

type inputShortWriter struct{}

func (inputShortWriter) Write(p []byte) (int, error) { return len(p) - 1, nil }

func TestInputResultsAndPrompt(t *testing.T) {
	var out bytes.Buffer
	read := Input(programio.NewLines(strings.NewReader("日本\r\n\nlast")), &out)
	assertValue(t, read(stringValue("Name: ")), object.RESULT_OBJ, "Ok(Some(日本))")
	assertValue(t, read(), object.RESULT_OBJ, "Ok(Some())")
	assertValue(t, read(), object.RESULT_OBJ, "Ok(Some(last))")
	assertValue(t, read(), object.RESULT_OBJ, "Ok(None)")
	assertValue(t, read(), object.RESULT_OBJ, "Ok(None)")
	if out.String() != "Name: " {
		t.Fatalf("unexpected prompt: %q", out.String())
	}
}

func TestInputFailures(t *testing.T) {
	assertValue(t, Input(nil, io.Discard)(), object.RESULT_OBJ, "Err(input_unavailable)")
	read := Input(programio.NewLines(inputBrokenReader{}), io.Discard)
	assertValue(t, read(), object.RESULT_OBJ, "Err(io_error)")
	read = Input(programio.NewLines(strings.NewReader("\xff\nok")), io.Discard)
	assertValue(t, read(), object.RESULT_OBJ, "Err(invalid_utf8)")
	assertValue(t, read(), object.RESULT_OBJ, "Ok(Some(ok))")
}

func TestPromptFailureDoesNotConsumeInput(t *testing.T) {
	for _, out := range []io.Writer{inputBrokenWriter{}, inputShortWriter{}} {
		lines := programio.NewLines(strings.NewReader("data"))
		assertValue(t, Input(lines, out)(stringValue("prompt")), object.RESULT_OBJ, "Err(io_error)")
		assertValue(t, Input(lines, io.Discard)(), object.RESULT_OBJ, "Ok(Some(data))")
	}
}

func TestInputMisuse(t *testing.T) {
	read := Input(nil, io.Discard)
	assertError(t, read(intIndex(1)), "argument to `input` must be STRING, got INTEGER")
	assertError(t, read(stringValue("a"), stringValue("b")), "wrong number of arguments to `input`. got=2, want=0..1")
}
