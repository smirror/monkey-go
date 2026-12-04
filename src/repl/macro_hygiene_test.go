package repl

import (
	"bytes"
	"strings"
	"testing"
)

func TestMacroHygienePersistsAcrossREPLInputs(t *testing.T) {
	cases := []struct {
		name, source, want string
	}{
		{"private expansion closures", `let temp = 10;
let make = macro(value) { let temp = value; fn() { temp; }; };
let first = make(1);
let second = make(2);
first() * 10 + second();
temp;
`, "12\n" + PROMPT + "10"},
		{"caller's function parameter", `let identity = macro(value) { let temp = 99; value; };
let run = fn(temp) { identity(temp); };
run(7);
`, "7"},
		{"redefined global does not replace captured binding", `let offset = 1;
let add = macro(value) { value + offset; };
let run = fn(offset) { add(2); };
let first = run(100);
let offset = 40;
first * 100 + run(100);
`, "303"},
		{"assignment reaches definition environment", `let mut count = 0;
let tick = macro() { count = count + 1; };
let run = fn(count) { tick(); count; };
run(9);
count;
`, "9\n" + PROMPT + "1"},
		{"later definition does not shadow a captured builtin", `let convert = macro(value) { int(value); };
let run = fn(int) { convert("3"); };
let first = run(fn(value) { 99; });
let int = fn(value) { 7; };
first * 10 + run(fn(value) { 99; });
`, "33"},
		{"method is independent of later lexical binding", `let size = macro(value) { value.len(); };
let run = fn(len) { size([1, 2, 3]); };
let first = run(fn(value) { 99; });
let len = fn(value) { 7; };
first * 10 + run(fn(value) { 99; });
`, "33"},
		{"helper macro redefinition affects future expansions", `let helper = macro(value) { value + 1; };
let outer = macro(value) { helper(value); };
let before = fn() { outer(2); };
let helper = macro(value) { value + 10; };
before() * 100 + outer(2);
`, "312"},
		{"explicit identifier is shared across submissions", `let define = macro(name: ident, value) { let mut name = value; };
let forward = macro(name: ident, value) { define(name, value); };
forward(answer, 40);
answer = answer + 2;
answer;
`, "42"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { checkTemplateREPL(t, tc.source, tc.want) })
	}
}

func TestMacroHygieneReportsOriginalNames(t *testing.T) {
	source := `let read = macro() { onlyCaller; };
let run = fn(onlyCaller) { read(); };
run(7);
42;
exit
`
	var out, errOut bytes.Buffer
	StartWithErrorWriter(strings.NewReader(source), &out, &errOut)
	for _, want := range []string{
		"<repl:1>:1:22: runtime error: identifier not found: onlyCaller",
		"at read (<repl:2>:1:28)",
		"at run (<repl:3>:1:1)",
	} {
		if !strings.Contains(errOut.String(), want) {
			t.Errorf("hygienic diagnostic missing %q: %q", want, errOut.String())
		}
	}
	if !strings.HasSuffix(out.String(), "42\n"+PROMPT) {
		t.Fatalf("REPL did not recover after the unbound definition name: %q", out.String())
	}
}

func TestREPLContinuesAfterMacroIdentifierArgumentError(t *testing.T) {
	source := `let define = macro(name: ident, value) { let name = value; };
define(1 + 2, 42);
define(answer, 42);
answer;
exit
`
	var out, errOut bytes.Buffer
	StartWithErrorWriter(strings.NewReader(source), &out, &errOut)
	for _, want := range []string{
		"<repl:2>:1:8: macro error:",
		"expects identifier for parameter name",
		"  | define(1 + 2, 42);",
	} {
		if !strings.Contains(errOut.String(), want) {
			t.Errorf("identifier diagnostic missing %q: %q", want, errOut.String())
		}
	}
	if strings.Count(errOut.String(), "macro error:") != 1 {
		t.Fatalf("valid later identifier expansion failed: %q", errOut.String())
	}
	if !strings.HasSuffix(out.String(), "42\n"+PROMPT+"42\n"+PROMPT) {
		t.Fatalf("explicit binding did not survive the failed expansion: %q", out.String())
	}
}
