package lexer

import (
	"monkey-go/src/token"
	"testing"
)

func TestEscapedStringRetainsSourceSpan(t *testing.T) {
	checkLocatedTokens(t, "\"あ\\n\" 42", []locatedToken{
		{token.STRING, "あ\n", pos(0, 1, 1), pos(7, 1, 6)},
		{token.INT, "42", pos(8, 1, 7), pos(10, 1, 9)},
		{token.EOF, "", pos(10, 1, 9), pos(10, 1, 9)},
	})
}

func TestNestedBlockCommentPreservesCoordinates(t *testing.T) {
	checkLocatedTokens(t, "/* あ\r\n/* */ */42", []locatedToken{
		{token.INT, "42", pos(16, 2, 9), pos(18, 2, 11)},
		{token.EOF, "", pos(18, 2, 11), pos(18, 2, 11)},
	})
}

func TestIncompleteTokens(t *testing.T) {
	for _, tc := range []struct{ input, message string }{
		{"\"abc\\", "unterminated string literal"},
		{"/* outer /* inner */", "unterminated block comment"},
		{"/*", "unterminated block comment"},
	} {
		t.Run(tc.input, func(t *testing.T) {
			l := New(tc.input)
			got := l.NextToken()
			if got.Type != token.ILLEGAL || !got.Incomplete {
				t.Fatalf("expected incomplete illegal token: %+v", got)
			}
			if got.LexicalError != tc.message || got.Literal != tc.input {
				t.Fatalf("unexpected error: %+v", got)
			}
			if got.Span.Start.Offset != 0 || got.Span.End.Offset != len(tc.input) {
				t.Fatalf("unexpected span: %+v", got.Span)
			}
			checkStableEOF(t, l)
		})
	}
}

func TestUnknownEscapeRecoversAfterClosingQuote(t *testing.T) {
	for _, escape := range []string{"q", "u", "🙂"} {
		source := "\"bad\\" + escape + "\" 42"
		l := New(source)
		got := l.NextToken()
		if got.Type != token.ILLEGAL || got.Incomplete {
			t.Fatalf("expected complete illegal token: %+v", got)
		}
		if got.LexicalError == "" {
			t.Fatal("missing escape diagnostic")
		}
		next := l.NextToken()
		if next.Type != token.INT || next.Literal != "42" {
			t.Fatalf("failed to recover: %+v", next)
		}
		checkStableEOF(t, l)
	}
}
