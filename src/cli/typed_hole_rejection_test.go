package cli

import (
	"strings"
	"testing"
)

func TestCommandsRejectUnreachableHoleBeforeEffects(t *testing.T) {
	path := writeProgram(t, `fn f(x:i64) { x - x }
print(42);
if (false) { ?body } else { 0 }`)
	for _, args := range [][]string{
		{"check", path},
		{"run", path},
		{"run", "--types", path},
		{"run", "--engine=vm", path},
		{"verify", "--function", "f", "--emit-smt", path},
	} {
		t.Run(strings.Join(args[:len(args)-1], " "), func(t *testing.T) {
			out, reports := assertTypedCommand(t, args, "", ExitFailure)
			if out != "" || !strings.Contains(reports, path+":3:14: type error:") || strings.Count(reports, "typed hole ?body") != 1 {
				t.Fatalf("stdout=%q stderr=%q", out, reports)
			}
		})
	}
}

func TestExportedFunctionRejectsHole(t *testing.T) {
	dir := t.TempDir()
	putModule(t, dir, "lib.mk", `export fn id<T>(x:T)->T { ?body }`)
	main := putModule(t, dir, "main.mk", `let lib = import("lib.mk")`)
	assertCheckResult(t, []string{"check", "--types", "--module-root", dir, main}, ExitFailure,
		"lib.mk:1:", "typed hole ?body: expected T", "x: T")
	assertCheckResult(t, []string{"run", "--module-root", dir, main}, ExitFailure,
		"lib.mk:1:", "unresolved typed hole ?body")
}

func TestModuleRejectsHoleInUnusedMacro(t *testing.T) {
	dir := t.TempDir()
	putModule(t, dir, "lib.mk", `macro pending() quote { ?body }; print(42); {"n": 1}`)
	main := putModule(t, dir, "main.mk", `let lib = import("lib.mk")`)
	for _, mode := range []string{"--engine=interp", "--types", "--engine=vm"} {
		assertCheckResult(t, []string{"run", mode, "--module-root", dir, main}, ExitFailure,
			"lib.mk:1:", "unresolved typed hole ?body")
	}
}
