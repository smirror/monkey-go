package engine

import (
	"bytes"
	"monkey-go/src/programio"
	"strings"
	"testing"
)

func TestSessionInput(t *testing.T) {
	var out bytes.Buffer
	s := NewSession(Options{Stdout: &out, Stdin: programio.NewLines(strings.NewReader("日本\n42"))})
	assertValue(t, s.Execute("first.mk", "let read = fn() { input(\"? \") }; read()"), "Ok(Some(日本))")
	assertValue(t, s.Execute("second.mk", "read()"), "Ok(Some(42))")
	assertValue(t, s.Execute("eof.mk", "input()"), "Ok(None)")
	if out.String() != "? ? " {
		t.Fatalf("unexpected prompts: %q", out.String())
	}
	assertValue(t, NewSession(Options{}).Execute("denied.mk", "input()"), "Err(input_unavailable)")
}

func TestSeparateSessionInput(t *testing.T) {
	a := NewSession(Options{Stdin: programio.NewLines(strings.NewReader("a\nb"))})
	b := NewSession(Options{Stdin: programio.NewLines(strings.NewReader("c"))})
	assertValue(t, a.Execute("a.mk", "input()"), "Ok(Some(a))")
	assertValue(t, b.Execute("b.mk", "input()"), "Ok(Some(c))")
	assertValue(t, a.Execute("a.mk", "input()"), "Ok(Some(b))")
	assertValue(t, b.Execute("b.mk", "input()"), "Ok(None)")
}
