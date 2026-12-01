package cli

import (
	"strings"
	"testing"
)

// In canonical terminal mode Ctrl+D on an empty input line is EOF, not
// a literal byte to tokenize as Monkey source.
func TestREPLCtrlDMatchesExit(t *testing.T) {
	for _, args := range [][]string{nil, {"repl"}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			code, out, errOut := invoke(args, "42\nexit\n")
			assertCleanREPLExit(t, code, out, errOut)
			eofCode, eofOut, eofErr := invoke(args, "42\n")
			assertCleanREPLExit(t, eofCode, eofOut, eofErr)
			if eofOut != out {
				t.Fatalf("EOF and exit output differ: %q vs %q", eofOut, out)
			}
		})
	}
}

func TestREPLImmediateEOF(t *testing.T) {
	code, out, errOut := invoke([]string{"repl"}, "")
	assertCleanREPLExit(t, code, out, errOut)
}

func assertCleanREPLExit(t *testing.T, code int, out, errOut string) {
	t.Helper()
	if code != ExitOK || errOut != "" {
		t.Fatalf("unexpected exit status or diagnostic: %d, %q", code, errOut)
	}
	for _, text := range []string{"Type 'exit' or press Ctrl+D (EOF) to quit.", "Goodbye ", "See you again!\n"} {
		if !strings.Contains(out, text) {
			t.Fatalf("missing %q in %q", text, out)
		}
	}
}
