package cli

import("strings";"testing")

func TestVMREPLPersistsDefinitions(t *testing.T){
	input:="let mut n=40\nfn read()->i64{n}\nn+=2\nread()\nexit\n"
	code,out,errOut:=invoke([]string{"repl","--engine=vm"},input)
	if code!=ExitOK || errOut!=""{t.Fatal(code,out,errOut)}
	if !strings.Contains(out,">> 42\n"){t.Fatal(out)}
}

func TestVMREPLFailureRecovery(t *testing.T){
	input:="let mut n=1\nn=2;1/0;let missing=42\nn\nmissing\nexit\n"
	code,out,errOut:=invoke([]string{"repl","--engine=vm"},input)
	if code!=ExitOK || !strings.Contains(out,">> 2\n"){t.Fatal(code,out,errOut)}
	if !strings.Contains(errOut,"division by zero") || !strings.Contains(errOut,"identifier not found"){t.Fatal(errOut)}
}

func TestCheckedREPLParityAfterFailure(t *testing.T) {
	const input = `let mut n=38
fn next(){n+=1;n}
macro twice(x) quote {unquote(x)+unquote(x)}
next()
input()
exit
print(next());1/0
print(next());let bad:i64=true
twice(next())
n
exit
`
	code, out, diag := invoke([]string{"repl", "--types"}, input)
	if code != ExitOK || !strings.Contains(out, ">> Ok(Some(exit))\n>> 40\n>> >> 83\n>> 42\n") {
		t.Fatal(code, out, diag)
	}
	if !strings.Contains(diag, "<repl:6>:1:16: runtime error") || !strings.Contains(diag, "<repl:7>:1:27: type error") {
		t.Fatal(diag)
	}
	got, stdout, stderr := invoke([]string{"repl", "--engine=vm"}, input)
	if got != code || stdout != out || stderr != diag {
		t.Fatalf("VM: %d %q %q, checked interpreter: %d %q %q", got, stdout, stderr, code, out, diag)
	}
}
