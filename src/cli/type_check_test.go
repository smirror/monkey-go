package cli

import (
	"strings"
	"testing"
)

func assertCheckResult(t *testing.T, args []string, wantCode int, diagnostics ...string) {
	t.Helper()
	code, out, errOut := invoke(args, "")
	if code != wantCode {
		t.Fatalf("check %q: exit=%d, want %d; stderr=%q", args, code, wantCode, errOut)
	}
	if out != "" {
		t.Fatalf("check executed program: %q", out)
	}
	if len(diagnostics) == 0 && errOut != "" {
		t.Fatalf("unexpected diagnostic: %q", errOut)
	}
	for _, want := range diagnostics {
		if !strings.Contains(errOut, want) {
			t.Fatalf("missing diagnostic %q: %q", want, errOut)
		}
	}
}

func TestOptInTypeCheckDoesNotExecute(t *testing.T) {
	path := writeProgram(t, "let x: i64 = 1 / 0; print(x); read_file(\"not-opened\"); x")
	assertCheckResult(t, []string{"check", "--types", path}, ExitOK)
}

func TestOptInTypeCheckReportsTypeErrors(t *testing.T) {
	path := writeProgram(t, "print(42); let x: i64 = \"bad\"")
	assertCheckResult(t, []string{"check", "--types", path}, ExitFailure,
		path+":1:", "type error: cannot assign String to i64")
}

func TestLegacyCheckRemainsSyntaxOnly(t *testing.T) {
	path := writeProgram(t, "print(42); let x: i64 = \"bad\"")
	assertCheckResult(t, []string{"check", path}, ExitOK)
}

func TestOptInCheckUsage(t *testing.T) {
	for _, args := range [][]string{{"check", "--types"}, {"check", "--types", "a", "b"}} {
		assertCheckResult(t, args, ExitUsage, usage)
	}
}

func TestOptInCheckSemanticErrors(t *testing.T) {
	path := writeProgram(t, "missing")
	assertCheckResult(t, []string{"check", "--types", path}, ExitFailure,
		"semantic error: identifier not found")
}

func TestOptInCheckSyntaxErrors(t *testing.T) {
	path := writeProgram(t, "let = 1")
	assertCheckResult(t, []string{"check", "--types", path}, ExitUsage,
		"syntax error:")
}

func TestNonePatternWarning(t *testing.T) {
	path := writeProgram(t, "print(match some(1) { none => 0 })")
	assertCheckResult(t, []string{"check", "--types", path}, ExitOK,
		path+":1:23: warning:", "'none' binds", "'None'", "'_'")
	assertCheckResult(t, []string{"check", path}, ExitOK)
	checkFileCommand(t, []string{"run", path}, "0\n")
	checkFileCommand(t, []string{"run", "--types", path}, "0\n")
	checkFileCommand(t, []string{"run", "--engine=vm", path}, "0\n")
}

func TestNonePatternInImportedModule(t *testing.T) {
	dir := t.TempDir()
	putModule(t, dir, "lib.mk", `let x = match some(1) { none => 0 }; {"x": x}`)
	path := putModule(t, dir, "main.mk", `let lib = import("lib.mk"); lib.x`)
	assertCheckResult(t, []string{"check", "--types", "--module-root", dir, path}, ExitOK,
		"lib.mk:1:25: warning: 'none' binds")
}

func TestNoneWarningPreservesCoverageError(t *testing.T) {
	path := writeProgram(t, "match some(1) { none => 0, Some(v) => v }")
	assertCheckResult(t, []string{"check", "--types", path}, ExitFailure,
		"warning: 'none' binds", "type error: unreachable or incompatible match pattern")
}

func TestIntentionalPatternBindings(t *testing.T) {
	for _, src := range []string{
		"match some(1) { none => none.unwrapOr(0) }",
		"match some(1) { none if none.isSome() => 1, _ => 0 }",
		"match some(1) { none => fn(){none} }",
		"match some(1) { Some(v) => v, None => 0 }",
		"match none() { Option.None() => 0 }",
		"match some(1) { some => some }",
		"match 1 { none => 0 }",
		"match some(1) { None => 1, none => 0 }",
		"struct S { none: Option<i64> } match (S{none:some(1)}) { S{none} => 0 }",
	} {
		assertCheckResult(t, []string{"check", "--types", writeProgram(t, src)}, ExitOK)
	}
}

func TestTypedSelfWarning(t *testing.T) {
	const decl = "struct Pt { x: i64 }\nimpl Pt { get(self: Pt) -> i64 { self.x } }\n"
	path := writeProgram(t, decl+"print(Pt.get(Pt{x:42}))")
	assertCheckResult(t, []string{"check", "--types", path}, ExitOK,
		path+":2:15: warning:", "associated function 'Pt.get'", "instance method")
	assertCheckResult(t, []string{"check", path}, ExitOK)
	checkFileCommand(t, []string{"run", "--types", path}, "42\n")
	checkFileCommand(t, []string{"run", "--engine=vm", path}, "42\n")

	wrong := writeProgram(t, decl+"Pt{x:42}.get()")
	assertCheckResult(t, []string{"check", "--types", wrong}, ExitFailure,
		"warning:", "associated function 'Pt.get'", "type error: unknown field get")
}
