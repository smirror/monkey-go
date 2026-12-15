package jit

import (
	"context"
	"fmt"
	"monkey-go/src/object"
	"monkey-go/src/typecheck"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Keep the external toolchain and its artifacts out of normal Monkey builds.
func TestAOT(t *testing.T) {
	if os.Getenv("MONKEY_TEST_AOT") != "1" {
		t.Skip("set MONKEY_TEST_AOT=1 with llc and cc installed")
	}
	t.Run("values", func(t *testing.T) { checkScalarCases(t, aotRunner(t)) })
	t.Run("faults", func(t *testing.T) { checkArithmeticFaults(t, aotRunner(t)) })
}

func aotRunner(t *testing.T) nativeRunner {
	dir := t.TempDir()
	obj, exe := filepath.Join(dir, "program.o"), filepath.Join(dir, "program")
	return func(ctx context.Context, checked *typecheck.Result) (object.Object, error) {
		ir, program, err := compileIR(checked)
		if err != nil {
			return nil, err
		}
		compile := exec.CommandContext(ctx, "llc", "-O2", "-filetype=obj", "-relocation-model=pic", "-o", obj, "-")
		compile.Stdin = strings.NewReader(ir)
		link := exec.CommandContext(ctx, "cc", obj, "-o", exe)
		for _, cmd := range []*exec.Cmd{compile, link} {
			if out, err := cmd.CombinedOutput(); err != nil {
				return nil, fmt.Errorf("%s: %w: %s", cmd.Args[0], err, out)
			}
		}
		return runNative(ctx, exec.CommandContext(ctx, exe), program)
	}
}
