package formatter

import "testing"

func TestListBoundaries(t *testing.T) {
	for _, src := range []string{
		`[1, 2; 3, 4,]`, `[1, 2;]`, `(42,)`, `[]`, `interface R { f(self) -> i64, }`,
		"fn f(x,) { x }; f(42, /* trailing */\n)", "[1,\n2,]", `let x: Box<A, B,> = v`,
	} {
		formatted, d := Format("valid.mk", src)
		if len(d) != 0 {
			t.Fatalf("%s: %v", src, d)
		}
		checkStable(t, src, formatted)
	}
	for _, src := range []string{`[,]`, `[1,;2]`, `[1,2,;]`, "[1\n2]", `fn f(,){1}`, `f(,)`, `f(1,,)`, `interface R{f(self)->i64;}`} {
		if got, d := Format("invalid.mk", src); got != src || len(d) == 0 {
			t.Errorf("invalid list rewritten or accepted: %s", src)
		}
	}
}
