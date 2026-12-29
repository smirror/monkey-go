package jit

import (
	"context"
	"errors"
	"monkey-go/src/compiler"
	"monkey-go/src/diagnostic"
	"monkey-go/src/engine"
	"monkey-go/src/object"
	"monkey-go/src/typecheck"
	"monkey-go/src/vm"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func lliForTest(t testing.TB) string {
	t.Helper()
	path, err := exec.LookPath("lli")
	if err == nil {
		return path
	}
	if os.Getenv("MONKEY_REQUIRE_LLI") == "1" {
		t.Fatal(err)
	}
	t.Skip("optional LLVM lli not installed")
	return ""
}

var scalarCases = []string{"let x=42;x",
	"let mut n=0; while n<5 {n+=1};n",
	"let mut x=0;while x<100 {x+=1; if x==42{return x;}};x",
	"for i in range(-1){1/0}",
	"let mut n=0;for i in range(3){for j in range(i){n+=j+i}};n",
	"fn sum(limit:i64)->i64{let mut n=0;for i in range(limit){n+=i};n};sum(7)+sum(7)",
	"fn inc(mut n:i64)->i64{n+=1;n};inc(inc(40))",
	"fn pos(n:i64)->Bool{n>0};pos(3)&&!pos(-5)",
	"fn add(a:i64,b:i64)->i64{a+b};add(40,2)",
	"fn choose(b:Bool)->i64{if b{return 42;};0};choose(true)",
	"fn go()->i64{42};go()",
	"40+2", "(10-3)*6", "-42", "-7/3", "-7%3", "42>=41", "true!=false", "!false", "if false {1/0}else{42}", "false && (1/0==0)", "true || (1/0==0)", "if true {if false {0}else{42}}else{0}", "9223372036854775807", "(-9223372036854775807-1) % -1", "()"}

func TestLowerScalarSubset(t *testing.T) {
	for _, source := range scalarCases {
		ir, err := Lower(engine.AnalyzeTypes("jit.mk", source))
		if err != nil || !strings.Contains(ir, "define i32 @main()") {
			t.Fatalf("%s: %v %s", source, err, ir)
		}
	}
	for _, source := range []string{"let x=[42];x", "fn id<T>(x:T)->T{x};id(42)", "fn unused(lazy x:i64)->i64{x};unused(42)", "for i in range(1,3){i}", "for i in range(1){break;}", "fn f(x:i64)->i64{x};f", "[42]", "1.5+2.0", "~1", "1 << 2", "let y=1;fn f(x:i64)->i64{x+y};f(42)", "1+true"} {
		if _, err := Lower(engine.AnalyzeTypes("jit.mk", source)); err == nil {
			t.Fatalf("accepted unsupported %s", source)
		}
	}
}

func TestLowerRejectsDeferredStatements(t *testing.T) {
	for _, source := range []string{
		"fn f(){let clean=fn(){()}; defer clean(); 42}; f()",
		"fn f(){defer { () }; 42}; f()",
	} {
		checked := engine.AnalyzeTypes("jit.mk", source)
		if len(checked.Diagnostics) != 0 {
			t.Fatal(checked.Diagnostics)
		}
		ir, err := Lower(checked)
		if ir != "" {
			t.Fatalf("generated native code for defer: %s", ir)
		}
		if err == nil || !strings.Contains(err.Error(), "unsupported defer") {
			t.Fatalf("%s: expected subset rejection without IR, got %v %s", source, err, ir)
		}
	}
}

type nativeRunner func(context.Context, *typecheck.Result) (object.Object, error)

func orcRunner(t *testing.T) nativeRunner {
	lli := lliForTest(t)
	return func(ctx context.Context, checked *typecheck.Result) (object.Object, error) {
		return Run(ctx, lli, checked)
	}
}

func TestORCInterpreterVMParity(t *testing.T) {
	checkScalarCases(t, orcRunner(t))
}

func checkScalarCases(t *testing.T, run nativeRunner) {
	for _, source := range scalarCases {
		t.Run(source, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			checked := engine.AnalyzeTypes("jit.mk", source)
			program, reports := compiler.Compile(checked)
			if len(reports) != 0 {
				t.Fatal(reports)
			}
			native, err := run(ctx, checked)
			stack := vm.Run(program)
			interpreted := engine.NewSession(engine.Options{Typed: true}).Execute("jit.mk", source)
			if err != nil {
				t.Fatal(err)
			}
			if len(stack.Diagnostics)+len(interpreted.Diagnostics) != 0 {
				t.Fatal(err, stack.Diagnostics, interpreted.Diagnostics)
			}
			compareNative(t, native, stack.Value, interpreted.Value)
		})
	}
}

func TestORCArithmeticFaults(t *testing.T) {
	checkArithmeticFaults(t, orcRunner(t))
}

func checkArithmeticFaults(t *testing.T, run nativeRunner) {
	for _, tc := range []struct {
		source  string
		want    error
		message string
	}{
		{"9223372036854775807+1", ErrOverflow, "overflow"},
		{"(-9223372036854775807-1)-1", ErrOverflow, "overflow"},
		{"9223372036854775807*2", ErrOverflow, "overflow"},
		{"-(-9223372036854775807-1)", ErrOverflow, "overflow"},
		{"fn bad(n:i64)->i64{42/n};bad(0)", ErrDivisionByZero, "division by zero"},
		{"let mut i=0;while i<4{i+=1;5%(i-3)}", ErrModuloByZero, "modulo by zero"},
		{"1/0", ErrDivisionByZero, "division by zero"},
		{"1%0", ErrModuloByZero, "modulo by zero"},
		{"(-9223372036854775807-1)/-1", ErrOverflow, "overflow"},
	} {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		checked := engine.AnalyzeTypes("jit.mk", tc.source)
		_, err := run(ctx, checked)
		cancel()
		if !errors.Is(err, tc.want) || !strings.HasPrefix(err.Error(), "jit.mk:1:") {
			t.Fatalf("%s: %v", tc.source, err)
		}
		p, reports := compiler.Compile(checked)
		if len(reports) != 0 {
			t.Fatal(reports)
		}
		stack := vm.Run(p)
		interp := engine.NewSession(engine.Options{Typed: true}).Execute("jit.mk", tc.source)
		checkFault(t, stack.Diagnostics, tc.message)
		checkFault(t, interp.Diagnostics, tc.message)
	}
}

func TestORCRejectsInvalidStateBeforeExecution(t *testing.T) {
	for _, source := range []string{
		"fn f()->i64{1};fn g()->i64{2};let h=if true{f}else{g};h()",
		"fn f()->i64{1};fn g()->i64{2};let mut h=f;while false{h=g};h()",
	} {
		checked := engine.AnalyzeTypes("join.mk", source)
		if len(checked.Diagnostics) > 0 {
			t.Fatal(checked.Diagnostics)
		}
		if _, err := Lower(checked); err == nil {
			t.Fatalf("accepted ambiguous target %s", source)
		}
	}
}

func TestORCDeadlineAndLocation(t *testing.T) {
	lli := lliForTest(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, err := Run(ctx, lli, engine.AnalyzeTypes("source.mk", "fn bad(x:i64)->i64{\n  42/x\n};bad(0)"))
	if !errors.Is(err, ErrDivisionByZero) || !strings.Contains(err.Error(), "source.mk:2:5:") {
		t.Fatalf("location: %v", err)
	}
	cancel()
	_, err = Run(ctx, lli, engine.AnalyzeTypes("loop.mk", "while true{()}"))
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func compareNative(t *testing.T, native object.Object, others ...object.Object) {
	t.Helper()
	for _, other := range others {
		if native == nil || other == nil {
			t.Fatal("missing scalar result")
		}
		if native.Type() != other.Type() || native.Inspect() != other.Inspect() {
			t.Fatalf("native %v interpreter or VM %v", native, other)
		}
	}
}

func checkFault(t *testing.T, reports []diagnostic.Diagnostic, want string) {
	t.Helper()
	if len(reports) != 1 || !strings.Contains(reports[0].Message, want) {
		t.Fatal(want, reports)
	}
}
