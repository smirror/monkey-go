package builtin

import (
	"monkey-go/src/object"
	"regexp"
	"strings"
	"testing"
)

func TestRegexResults(t *testing.T) {
	text := func(s string) object.Object { return &object.String{Value: s} }
	for _, tc := range []struct {
		result object.Object
		want   string
	}{
		{regexIsMatch(text("^.$"), text("🐒")), "Ok(true)"},
		{regexIsMatch(text("^.$"), text("e\u0301")), "Ok(false)"},
		{regexIsMatch(text(""), text("")), "Ok(true)"},
		{regexCaptures(text("x"), text("a")), "Ok(None)"},
		{regexCaptures(text("(x)?()"), text("")), "Ok(Some([Some(), None, Some()]))"},
		{regexCaptures(text("(x){0}"), text("x")), "Ok(Some([Some(), None]))"},
		{regexCaptures(text("(?P<letter>\\p{L})+"), text("🐒日本")), "Ok(Some([Some(日本), Some(本)]))"},
		{regexReplaceFirst(text("a|ab"), text("ab"), text("$0")), "Ok($0b)"},
		{regexReplaceFirst(text(""), text("🐒"), text("!")), "Ok(!🐒)"},
		{regexReplaceFirst(text("q"), text("abc"), text("")), "Ok(abc)"},
		{regexReplaceFirst(text("."), text("a\nb"), text("")), "Ok(\nb)"},
		{regexIsMatch(text("["), text("")), "Err(invalid_regex)"},
		{regexCaptures(text("(?=x)"), text("x")), "Err(invalid_regex)"},
		{regexReplaceFirst(text("a"), text("\xff"), text("x")), "Err(invalid_utf8)"},
		{regexReplaceFirst(text("a"), text(""), text("\xff")), "Err(invalid_utf8)"},
	} {
		if got := tc.result.Inspect(); got != tc.want {
			t.Errorf("got %q want %q", got, tc.want)
		}
	}
}

func TestRegexLimits(t *testing.T) {
	text := func(s string) object.Object { return &object.String{Value: s} }
	full := text(strings.Repeat("a", maxDataBytes))
	for _, tc := range []struct {
		result object.Object
		want   string
	}{
		{regexIsMatch(text("a"), full), "Ok(true)"},
		{regexIsMatch(text("x"), text(strings.Repeat("x", maxDataBytes+1))), "Err(too_large)"},
		{regexIsMatch(text(strings.Repeat("x", maxRegexBytes+1)), text("")), "Err(too_large)"},
		{regexIsMatch(text(strings.Repeat("()", maxRegexGroups)), text("")), "Ok(true)"},
		{regexIsMatch(text(strings.Repeat("()", maxRegexGroups+1)), text("")), "Err(too_complex)"},
		{regexIsMatch(text(strings.Repeat("x", maxRegexSize-1)), text("")), "Ok(false)"},
		{regexIsMatch(text(strings.Repeat("x", maxRegexBytes)), text("")), "Err(too_complex)"},
		{regexIsMatch(text("a{1000}"), text("")), "Err(too_complex)"},
		{regexIsMatch(text("a{1000}b"), text("")), "Err(too_complex)"},
		{regexIsMatch(text("(?:ab{5,}){200}"), text("")), "Err(too_complex)"},
		{regexIsMatch(text("a{10}"), full), "Err(too_complex)"},
		{regexIsMatch(text("a{10}"), text("aaaaaaaaaa")), "Ok(true)"},
		{regexReplaceFirst(text("a"), full, text("ab")), "Err(too_large)"},
	} {
		if got := tc.result.Inspect(); got != tc.want {
			t.Errorf("got %.64q want %q", got, tc.want)
		}
	}
	replaced, ok := regexReplaceFirst(text("a"), full, text("b")).(*object.Result).Get()
	if !ok || len(replaced.Inspect()) != maxDataBytes || replaced.Inspect()[0] != 'b' {
		t.Fatal("replacement at limit")
	}
}

func FuzzRegex(f *testing.F) {
	for _, pattern := range []string{"", "(a)?()", "[", "\\p{Han}+", "(a){0}", "(?:a?){1000}"} {
		f.Add(pattern, "🐒ab", "$0")
	}
	f.Fuzz(func(t *testing.T, pattern, text, literal string) {
		args := []object.Object{&object.String{Value: pattern}, &object.String{Value: text}, &object.String{Value: literal}}
		got, ok := regexReplaceFirst(args...).(*object.Result).Get()
		if !ok {
			return
		}
		re := regexp.MustCompile(pattern)
		checkRegexCaptures(t, re, text, args[:2])
		want := text
		if match := re.FindStringIndex(text); match != nil {
			want = text[:match[0]] + literal + text[match[1]:]
		}
		if got.(*object.String).Value != want || len(want) > maxDataBytes {
			t.Fatal("incorrect literal replacement")
		}
	})
}

func checkRegexCaptures(t *testing.T, re *regexp.Regexp, text string, args []object.Object) {
	t.Helper()
	captures, success := regexCaptures(args...).(*object.Result).Get()
	if !success {
		t.Fatal("capture disagrees with replacement")
	}
	groups, present := captures.(*object.Option).Get()
	if present != re.MatchString(text) {
		t.Fatal("inconsistent match")
	}
	if present && groups.(*object.Array).Len() != 1+re.NumSubexp() {
		t.Fatal("incorrect group count")
	}
}
