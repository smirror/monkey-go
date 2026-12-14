package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestVMFileEngineParity(t *testing.T) {
	path := writeProgram(t, "fn id[T](x:T)->T{x}; fn make(x:i64)->fn(i64)->i64{fn(y:i64)->i64{x+y}};let f=make(40);print(id(f(2)),args()[0],args()[1]);99")
	for _, engine := range []string{"interp", "vm"} {
		code, out, errOut := invoke([]string{"run", "--engine="+engine, "--types", path, "日本", "--fs-write"}, "")
		if code != ExitOK || out != "42\n日本\n--fs-write\n" || errOut != "" {
			t.Fatalf("%s: %d %q %q", engine, code, out, errOut)
		}
	}
	code, out, errOut := invoke([]string{"run", "--engine=vm", path, "日本", "--fs-write"}, "")
	if code != ExitOK || out != "42\n日本\n--fs-write\n" || errOut != "" {
		t.Fatalf("implicit checking: %d %q %q", code, out, errOut)
	}
}

func TestVMFileEngineDiagnostics(t *testing.T) {
	for _, tc := range []struct{
		source, want, output string
		code int
	}{
		{"let = 1", "syntax error:", "", ExitUsage},
		{"print(1);let n:i64=true", "type error:", "", ExitFailure},
		{"print(1);input()", "compile error:", "", ExitFailure},
		{"print(1);1/0", "runtime error: division by zero", "1\n", ExitFailure},
	} {
		path := writeProgram(t, tc.source)
		code, out, errOut := invoke([]string{"run", "--engine=vm", path}, "")
		if code != tc.code || out != tc.output || !strings.Contains(errOut, tc.want) || !strings.Contains(errOut,path) {
			t.Fatalf("%s: %d %q %q",tc.source,code,out,errOut)
		}
	}
}

func TestVMEngineGrantBoundary(t *testing.T) {
	path := writeProgram(t, "42")
	for _, flags := range [][]string{
		{"--engine=unknown"},
		{"--engine=vm", "--fs-root", t.TempDir()},
		{"--engine=vm", "--fs-write"},
		{"--engine=vm", "--module-root", t.TempDir()},
	} {
		args := append(append([]string{"run"},flags...),path)
		code,out,errOut:=invoke(args,"")
		if code!=ExitUsage||out!=""||!strings.Contains(errOut,usage){t.Fatalf("%v: %d %q %q",args,code,out,errOut)}
	}
	code,out,errOut:=invoke([]string{"repl","--engine=vm","--module-root",t.TempDir()},"")
	if code!=ExitUsage||out!=""||!strings.Contains(errOut,usage){t.Fatalf("repl: %d %q %q",code,out,errOut)}
}

func TestVMOutputFailure(t *testing.T) {
	var errOut bytes.Buffer
	code := Run([]string{"run","--engine=vm",writeProgram(t,"print(42)")}, Streams{In:strings.NewReader(""),Out:brokenWriter{},Err:&errOut})
	if code!=ExitFailure||!strings.Contains(errOut.String(),"io error:"){t.Fatalf("%d %q",code,errOut.String())}
}

func TestVMPrintShadowingAndEvaluationOrder(t *testing.T) {
	path:=writeProgram(t,"let mut n=0;print(n+=1,n+=1);let print=fn(x:i64)->i64{x+1};1/(print(41)-42)")
	code,out,errOut:=invoke([]string{"run","--engine=vm",path},"")
	if code!=ExitFailure||out!="1\n2\n"||!strings.Contains(errOut,"division by zero"){t.Fatalf("%d %q %q",code,out,errOut)}
}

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
