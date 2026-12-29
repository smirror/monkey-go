package conformance

import (
	"strings"
	"testing"
)

const regexModule = `let r=import("std:regex");`

func TestStandardRegex(t *testing.T) {
	for _, tc := range []struct{ expr, want string }{
		{`let f=r.isMatch;(f("^\\p{Han}+$","日本"),f("^\\w+$","日本"),f("^.$","🐒"))`, "(Ok(true), Ok(false), Ok(true))"},
		{`let c:Result<Option<Array<Option<String>>>,String>=r.captures("(a)?(b*)","x");c`, "Ok(Some([Some(), None, Some()]))"},
		{`r.captures("([0-9]+)点","🐒42点と5点")`, "Ok(Some([Some(42点), Some(42)]))"},
		{`r.captures("x","")`, "Ok(None)"},
		{`r.replaceFirst("a|ab","🐒aba","$1")`, "Ok(🐒$1ba)"},
		{`(r.isMatch("(",""),r.captures("(a)\\1","aa"),r.replaceFirst("(?=a)","a",""))`, "(Err(invalid_regex), Err(invalid_regex), Err(invalid_regex))"},
		{`r.isMatch("(?:abc){900}","a")`, "Err(too_complex)"},
		{`r.isMatch("` + strings.Repeat("a", 2049) + `","")`, "Err(too_large)"},
	} {
		checkValue(t, regexModule+tc.expr, tc.want)
	}
}

func TestRegexSignatures(t *testing.T) {
	for _, expr := range []string{`r.isMatch(42,"")`, `r.replaceFirst("", "")`, `r.captures("x", 42)`, `regexIsMatch("", "")`, `r.regexCaptures("", "")`} {
		got := compareChecked(t, regexModule+"print(42);"+expr)
		if len(got.Diagnostics) == 0 || got.Stdout != "" {
			t.Fatal(expr, got)
		}
	}
}
