package repl

import (
	"bytes"
	"strings"
	"testing"
)

func TestVMREPLPersistentSession(t *testing.T) {
	var out, errOut bytes.Buffer
	input := "let mut n=40\nfn read()->i64{n}\nn+=2\nread()\nexit\n"
	if !RunWithVM(strings.NewReader(input), &out, &errOut) {
		t.Fatal(errOut.String())
	}
	if errOut.Len() != 0 {
		t.Fatal(errOut.String())
	}
	if !strings.Contains(out.String(), PROMPT+"42\n") {
		t.Fatal(out.String())
	}
}
