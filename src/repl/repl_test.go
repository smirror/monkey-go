package repl

import (
	"bytes"
	"strings"
	"testing"
)

func TestMultilineArrayForInREPL(t *testing.T) {
	input := "let mut total = 0;\nfor i in [1, 2, 3] {\n  total = total + i;\n}\ntotal;\nexit\n"
	var out bytes.Buffer
	Start(strings.NewReader(input), &out)
	if got := out.String(); !strings.Contains(got, "6\n") {
		t.Fatalf("expected total 6 in REPL output, got %q", got)
	}
	if !strings.Contains(out.String(), CONTINUATION_PROMPT) {
		t.Fatalf("REPL did not prompt for continued input: %q", out.String())
	}
}

func TestMultilineForInREPL(t *testing.T) {
	input := "let mut total = 0;\nfor i in range(2, 5) {\n  total = total + i;\n} // result: 9\ntotal;\nexit\n"
	var out bytes.Buffer
	Start(strings.NewReader(input), &out)
	if got := out.String(); !strings.Contains(got, "9\n") {
		t.Fatalf("expected total 9 in REPL output, got %q", got)
	}
}

func TestInputBalanceIgnoresStringsAndComments(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{`f"line {1 +`, true},
		{`f"outer {f"inner {1}"`, true},
		{`f"{{{1}}}"`, false},
		{`f"{1} bad } text"`, false},
		{"for i in range(3) {\n", true},
		{"for i in range(3) {\n i;\n}\n", false},
		{"for i in [\n1, 2] { }\n", false},
		{"for i in range(2) { // }\n", true},
		{"for i in [\"{\", \"}\"] { }\n", false},
		{"for i in range(2) {\n i;\n} // {\n", false},
	}
	for _, tt := range tests {
		if got := needsMoreInput(tt.input); got != tt.want {
			t.Errorf("needsMoreInput(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestREPLStringsAndNestedBlockComments(t *testing.T) {
	input := "/* outer {\n/* inner ] */\n*/ let text = \"a\\\"{\";\ntext.len()\n\"bad\\q\"\n42\nexit\n"
	var out, errOut bytes.Buffer
	StartWithErrorWriter(strings.NewReader(input), &out, &errOut)
	if !strings.Contains(out.String(), CONTINUATION_PROMPT) {
		t.Fatalf("missing continuation prompt: %q", out.String())
	}
	if !strings.Contains(out.String(), "3\n") || !strings.Contains(out.String(), "42\n") {
		t.Fatalf("missing evaluated values: %q", out.String())
	}
	if !strings.Contains(errOut.String(), "invalid string escape") {
		t.Fatalf("missing diagnostic: %q", errOut.String())
	}
}

func TestREPLEOFInsideBlockComment(t *testing.T) {
	var out, errOut bytes.Buffer
	StartWithErrorWriter(strings.NewReader("/* unfinished\n"), &out, &errOut)
	if !strings.Contains(errOut.String(), "unterminated block comment") {
		t.Fatalf("missing EOF diagnostic: %q", errOut.String())
	}
}

func TestREPLIndexDisplaysDirectValues(t *testing.T) {
	var out, errOut bytes.Buffer
	input := "[10, 20, 30][-1]\n\"abc\"[-1]\n[1][0] + 2\n[][0]\n[1].get(0)\nexit\n"
	StartWithErrorWriter(strings.NewReader(input), &out, &errOut)
	want := PROMPT + "30\n" + PROMPT + "c\n" + PROMPT + "3\n" + PROMPT + "None\n" + PROMPT + "Some(1)\n" + PROMPT
	if out.String() != want {
		t.Fatalf("unexpected REPL output: %q", out.String())
	}
	if errOut.Len() != 0 {
		t.Fatalf("unexpected diagnostic: %s", errOut.String())
	}
}
