package repl

import (
	"bytes"
	"strings"
	"testing"
)

func TestREPLSourceAndProgramInputShareBuffer(t *testing.T) {
	var out, errOut bytes.Buffer
	source := "input(\"name: \")\n日本\ninput()\nexit\n40 + 2\nexit\n"
	ok := Run(strings.NewReader(source), &out, &errOut)
	if !ok || errOut.Len() != 0 {
		t.Fatalf("REPL failed: %s", errOut.String())
	}
	want := PROMPT + "name: Ok(Some(日本))\n" + PROMPT + "Ok(Some(exit))\n" + PROMPT + "42\n" + PROMPT
	if out.String() != want {
		t.Fatalf("unexpected output: %q, want %q", out.String(), want)
	}
}

func TestREPLProgramInputEOF(t *testing.T) {
	var out, errOut bytes.Buffer
	if !Run(strings.NewReader("input()\n"), &out, &errOut) {
		t.Fatal("EOF failed")
	}
	if out.String() != PROMPT+"Ok(None)\n"+PROMPT {
		t.Fatalf("unexpected output: %q", out.String())
	}
	if errOut.Len() != 0 {
		t.Fatalf("unexpected diagnostic: %s", errOut.String())
	}
}
