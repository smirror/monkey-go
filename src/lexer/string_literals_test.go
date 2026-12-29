package lexer

import (
	"testing"

	"monkey-go/src/token"
)

func TestExtendedStringLiterals(t *testing.T) {
	for _, tc := range []struct{ src, want string }{
		{`"\x00\x41b\xFF"`, "\x00Ab\xff"},
		{`"\u{0}\u{a}\u{8A00}\u{1F30F}\u{10ffff}"`, "\x00\n言🌏\U0010ffff"},
		{`"\xC3\xa9\\u{41}"`, `é\u{41}`},
		{"``", ""}, {"`a\r\n\"//\\n{x}日本語`", "a\r\n\"//\\n{x}日本語"},
	} {
		l := New(tc.src + " 42")
		got := l.NextToken()
		if got.Type != token.STRING || got.Literal != tc.want {
			t.Errorf("%s: %q (%s)", tc.src, got.Literal, got.LexicalError)
		}
		if got.Span.End.Offset != len(tc.src) || l.NextToken().Literal != "42" {
			t.Errorf("bad boundary after %s", tc.src)
		}
	}
}

func TestMalformedStringEscapes(t *testing.T) {
	for _, src := range []string{
		`"\x"`, `"\x0"`, `"\xgg"`, `"\x+1"`, `"\u{}"`, `"\u1234"`, `"\u{41"`,
		`"\u{d800}"`, `"\u{DFFF}"`, `"\u{110000}"`, `"\u{0000041}"`, `"\u{1_2}"`,
		`f"\u{D800}"`, `f"\u{abc"`, `f"\xZ0"`,
	} {
		l := New(src + " 42")
		got := l.NextToken()
		if got.Type != token.ILLEGAL || got.LexicalError == "" {
			t.Errorf("expected invalid escape in %s, got %+v", src, got)
		}
		if got.Incomplete || l.NextToken().Literal != "42" {
			t.Errorf("failed to recover from %s", src)
		}
	}
	if tok := New("`open").NextToken(); tok.Type != token.ILLEGAL || !tok.Incomplete {
		t.Fatal(tok)
	}
}

func TestInterpolationEscapesAreNotSyntax(t *testing.T) {
	l := New(`f"\x7b\u{7b}{42}\u{7d}}}"`)
	for _, want := range []string{"{{", "42", "}}"} {
		if tok := l.NextToken(); tok.Literal != want {
			t.Fatalf("want %q, got %+v", want, tok)
		}
	}
	checkStableEOF(t, l)
}
