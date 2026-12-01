package cli

import "testing"

func TestScriptReadsStdin(t *testing.T) {
	path := writeProgram(t, "print(input(\"name: \")); print(input()); print(input());")
	code, out, errOut := invoke([]string{"run", path}, "日本\r\n\n")
	if code != ExitOK || errOut != "" {
		t.Fatalf("run failed: %d, %q", code, errOut)
	}
	if out != "name: Ok(Some(日本))\nOk(Some())\nOk(None)\n" {
		t.Fatalf("unexpected output: %q", out)
	}
}
