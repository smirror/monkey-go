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
