package cli

import "testing"

func TestVMFileInput(t *testing.T) {
	path := writeProgram(t, `print(input("name: "));print(input());print(input())`)
	code, out, errOut := invoke([]string{"run", "--engine=vm", path}, "日本\r\n\n")
	if code != ExitOK || errOut != "" {
		t.Fatal(code, errOut)
	}
	if out != "name: Ok(Some(日本))\nOk(Some())\nOk(None)\n" {
		t.Fatal(out)
	}
}
