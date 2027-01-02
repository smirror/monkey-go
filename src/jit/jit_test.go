package jit

import (
	"context"
	"errors"
	"monkey-go/src/engine"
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

func TestLowerScalarSubset(t *testing.T) {
	for _, tc := range contractCases {
		t.Run(tc.ID, func(t *testing.T) {
			ir, err := Lower(engine.AnalyzeTypes("jit.mk", tc.Source))
			if err != nil || !strings.Contains(ir, "define i32 @main()") {
				t.Fatalf("%s: %v %s", tc.Source, err, ir)
			}
		})
	}
	for _, source := range []string{"let x=[42];x", "fn id<T>(x:T)->T{x};id(42)", "fn unused(lazy x:i64)->i64{x};unused(42)", "for i in range(1,3,1){i}", "for i in range(1){break;}", "fn f(x:i64)->i64{x};f", "[42]", "1.5+2.0", "~1", "1 << 2", "let y=1;fn f(x:i64)->i64{x+y};f(42)", "1+true"} {
		if _, err := Lower(engine.AnalyzeTypes("jit.mk", source)); err == nil {
			t.Fatalf("accepted unsupported %s", source)
		}
	}
}

func TestUnsupportedAtSource(t *testing.T) {
	for _, source := range []string{"\nfor i in range(1,3,1){i}", "\n1 << 2", "\n[42]"} {
		ir, err := Lower(engine.AnalyzeTypes("reject.mk", source))
		if ir != "" || err == nil {
			t.Fatalf("expected rejection without IR: %s", source)
		}
		if !strings.Contains(err.Error(), "reject.mk:2:") {
			t.Fatalf("missing position for %q: %v", source, err)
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

func TestORCInterpreterVMParity(t *testing.T) {
	checkORCCases(t, false)
}

func TestORCArithmeticFaults(t *testing.T) {
	checkORCCases(t, true)
}

func checkORCCases(t *testing.T, faults bool) {
	t.Helper()
	lli := lliForTest(t)
	for _, tc := range contractCases {
		if (tc.Want.Line != 0) != faults {
			continue
		}
		t.Run(tc.ID, func(t *testing.T) {
			checkManaged(t, tc, "")
			checkORC(t, lli, tc)
		})
	}
}

func checkORC(t *testing.T, lli string, tc scalarCase) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	got := nativeObservation(Run(ctx, lli, engine.AnalyzeTypes("jit.mk", tc.Source)))
	if got != tc.Want {
		t.Errorf("ORC: got %+v, want %+v", got, tc.Want)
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
