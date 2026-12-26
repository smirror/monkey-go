package conformance

import (
	"bytes"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"

	"monkey-go/src/engine"
	"monkey-go/src/fileio"
	"monkey-go/src/programio"
)

type fileGrantCase struct {
	read, write      bool
	result, contents string
}

func TestCheckedFileGrants(t *testing.T) {
	for _, tc := range []fileGrantCase{
		{false, false, "(Err(permission_denied), Err(permission_denied), Err(permission_denied))", "old"},
		{true, false, "(Ok(old), Err(permission_denied), Ok(old))", "old"},
		{false, true, "(Err(permission_denied), Ok(6), Err(permission_denied))", "日本"},
		{true, true, "(Ok(old), Ok(6), Ok(日本))", "日本"},
	} {
		for _, factory := range []Factory{checkedInterpreter, checkedVM} {
			tc.exercise(t, factory, `(read_file("data"), write_file("data","日本"), read_file("data"))`)
			tc.exercise(t, factory, `(readFile("data"), writeFile("data","日本"), readFile("data"))`)
		}
	}
}

func (tc fileGrantCase) exercise(t *testing.T, factory Factory, source string) {
	t.Helper()
	root := dataRoot(t)
	s := factory(engine.Options{Files: fileio.Access{Root: root, Read: tc.read, Write: tc.write}})
	tc.checkAccess(t, s, root, source)
}

func dataRoot(t *testing.T) *os.Root {
	t.Helper()
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := root.Close(); err != nil {
			t.Error(err)
		}
	})
	if err := root.WriteFile("data", []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	return root
}

func (tc fileGrantCase) checkAccess(t *testing.T, s Session, root *os.Root, source string) {
	t.Helper()
	got := s.Execute("io.mk", source)
	if got.Value == nil || got.Value.Inspect() != tc.result {
		t.Fatalf("%+v: %+v", tc, got)
	}
	failed := s.Execute("denied.mk", `write_file("data","oops"); let bad: i64="not an integer"`)
	if len(failed.Diagnostics) == 0 {
		t.Fatal("expected a pre-execution diagnostic")
	}
	if content, err := root.ReadFile("data"); err != nil || string(content) != tc.contents {
		t.Fatalf("%q %v", content, err)
	}
}

func TestIOBuiltinShadowing(t *testing.T) {
	checkValue(t, `fn readFile(x){x} fn writeFile(x,y){x+y} fn inputStream(){1}
		writeFile(readFile(41),inputStream())`, "42")
}

func TestCheckedInputAndEvaluationOrder(t *testing.T) {
	data := "日本\r\nnext\n"
	run := checkedPair(t, Case{Name: "input", Stdin: &data})
	bad := run(Step{File: "bad.mk", Source: `input("early"); print(1); true+1`})
	if len(bad.Diagnostics) == 0 || bad.Stdout != "" {
		t.Fatal(bad)
	}
	got := run(Step{File: "ok.mk", Source: `fn twice(lazy x){print(x,x)};twice(input("prompt> "));input()`})
	if got.Stdout != "prompt> prompt> Ok(Some(日本))\nOk(Some(next))\n" || got.Value == nil {
		t.Fatal(got)
	}
	if got.Value.Inspect != "Ok(None)" {
		t.Fatal(got.Value)
	}
}

type failedOutput struct{}

func (failedOutput) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestCheckedOutputError(t *testing.T) {
	run := func(factory Factory) engine.Result {
		lines := programio.NewLines(strings.NewReader("line\n"))
		s := factory(engine.Options{Stdin: lines, Stdout: failedOutput{}})
		got := s.Execute("input.mk", `(input("name"),input())`)
		if got.Value == nil || got.Value.Inspect() != "(Err(io_error), Ok(Some(line)))" {
			t.Fatal(got)
		}
		return s.Execute("io.mk", "print(42)")
	}
	a, b := run(checkedInterpreter), run(checkedVM)
	if !reflect.DeepEqual(a.Diagnostics, b.Diagnostics) {
		t.Fatalf("%+v / %+v", a.Diagnostics, b.Diagnostics)
	}
	if len(a.Diagnostics) != 1 || a.Diagnostics[0].Kind != "io" {
		t.Fatal(a)
	}
}

func TestGoExecutionModes(t *testing.T) {
	for _, factory := range []Factory{interpreter, checkedInterpreter, checkedVM} {
		var out bytes.Buffer
		args := []string{"first"}
		s := factory(engine.Options{Args: args, Stdout: &out})
		args[0] = "changed"
		result := s.Execute("run.mk", `let mut n=1;fn next(){n+=1};print(args(),next());next()`)
		if out.String() != "[first]\n2\n" || result.Value == nil {
			t.Fatal(out.String(), result)
		}
		if result.Value.Inspect() != "3" {
			t.Fatal(result.Value)
		}
	}
}

func TestGoUncheckedDefault(t *testing.T) {
	unchecked := engine.NewSession(engine.Options{})
	legacy := unchecked.Execute("legacy.mk", `let mut a=1;a="x";a`)
	if legacy.Value == nil || legacy.Value.Inspect() != "x" {
		t.Fatal(legacy)
	}
	checked := compareChecked(t, `let mut a=1;a="x";a`)
	if len(checked.Diagnostics) != 1 || checked.Diagnostics[0].Kind != "type" {
		t.Fatal(checked)
	}
}
