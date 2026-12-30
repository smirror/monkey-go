package repl

import (
	"bytes"
	"strings"
	"testing"
)

func TestVMREPLSharesProgramInput(t *testing.T) {
	var out, errOut bytes.Buffer
	source := "input(\"name: \")\n日本\ninput()\nexit\n40 + 2\nexit\n"
	if !RunWithVM(strings.NewReader(source), &out, &errOut) {
		t.Fatal(errOut.String())
	}
	if errOut.Len() != 0 {
		t.Fatal(errOut.String())
	}
	want := PROMPT + "name: Ok(Some(日本))\n" + PROMPT + "Ok(Some(exit))\n" + PROMPT + "42\n" + PROMPT
	if out.String() != want {
		t.Fatal(out.String(), want)
	}
}
