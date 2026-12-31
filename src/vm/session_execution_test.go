package vm

import (
	"monkey-go/src/compiler"
	"monkey-go/src/engine"
	"testing"
)

func TestPersistentMachineReusesClosures(t *testing.T) {
	analysis := engine.NewTypeSession()
	var compile compiler.Session
	runtime := NewSession(Options{})
	for _, tc := range []struct{ source, want string }{
		{"let mut x=40", "40"},
		{"fn read()->i64{x}", "fn(){\nx\n}"},
		{"x+=2", "42"},
		{"read()", "42"},
	} {
		p, reports := compile.Compile(analysis.Analyze("repl.mk", tc.source))
		if len(reports) != 0 {
			t.Fatal(reports)
		}
		result, accepted := runtime.Append(p)
		if !accepted || len(result.Diagnostics) != 0 {
			t.Fatal(result)
		}
		if result.Value.Inspect() != tc.want {
			t.Fatal(result.Value)
		}
	}
}

func TestPersistentMachineRestoresRootAfterError(t *testing.T) {
	analysis := engine.NewTypeSession()
	var compile compiler.Session
	runtime := NewSession(Options{})
	for _, tc := range []struct {
		source, want string
		failed       bool
	}{
		{"let mut x=1;fn fail()->i64{x=2;1/0};x", "1", false},
		{"fail()", "", true},
		{"x", "2", false},
	} {
		p, reports := compile.Compile(analysis.Analyze("repl.mk", tc.source))
		if len(reports) != 0 {
			t.Fatal(reports)
		}
		result, accepted := runtime.Append(p)
		if !accepted {
			t.Fatal(result)
		}
		assertPersistentResult(t, result, tc.want, tc.failed)
	}
}

func assertPersistentResult(t *testing.T, result Result, want string, failed bool) {
	t.Helper()
	if failed {
		if len(result.Diagnostics) != 1 {
			t.Fatal(result)
		}
		return
	}
	if len(result.Diagnostics) != 0 {
		t.Fatal(result)
	}
	if result.Value.Inspect() != want {
		t.Fatal(result.Value)
	}
}

func TestRecursiveMacroFrames(t *testing.T) {
	checked := engine.AnalyzeTypes("rec.mk", `macro via(x){x}
		fn f(n:i64)->i64{if n==0 {via(1/n)}else{via(f(n-1))}}
		f(2)`)
	program, reports := compiler.Compile(checked)
	if len(reports) != 0 {
		t.Fatal(reports)
	}
	result := Run(program)
	if len(result.Diagnostics) != 1 {
		t.Fatal(result)
	}
	stack := result.Diagnostics[0].Stack
	if len(stack) != 6 {
		t.Fatal(stack)
	}
	for i, frame := range stack {
		if frame.Name != [2]string{"via", "f"}[i%2] {
			t.Fatal(stack)
		}
	}
}
