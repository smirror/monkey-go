package engine

import "testing"

func TestStringPredicates(t *testing.T) {
	for _, typed := range []bool{false, true} {
		for _, tc := range []struct{ source, want string }{
			{`"犬猫鳥".contains("猫")`, "true"},
			{`"犬猫鳥".startsWith("猫")`, "false"},
			{`"犬猫鳥".endsWith("猫")`, "false"},
			{`"".contains("") && "x".startsWith("") && "".endsWith("")`, "true"},
			{`"Go".contains("go")`, "false"},
			{`"a".endsWith("aa")`, "false"},
			{`let mut n=0; fn next(){ n+=1; if n==1 { "abc" } else { "a" } }; let found=next().startsWith(next()); (found,n)`, "(true, 2)"},
		} {
			result := NewSession(Options{Typed: typed}).Execute("strings.mk", tc.source)
			if len(result.Diagnostics) != 0 || result.Value == nil || result.Value.Inspect() != tc.want {
				t.Errorf("typed=%v %s: got %+v, want %s", typed, tc.source, result, tc.want)
			}
		}
		for _, source := range []string{`"x".contains(1)`, `(1).startsWith("x")`, `"x".endsWith()`, `"x".contains("x","y")`, `contains("x","x")`} {
			result := NewSession(Options{Typed: typed}).Execute("strings.mk", source)
			if len(result.Diagnostics) == 0 {
				t.Errorf("typed=%v accepted %s", typed, source)
			}
		}
	}
}
