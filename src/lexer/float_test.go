package lexer

import (
	"monkey-go/src/token"
	"testing"
)

func TestFloatTokensAndSpans(t *testing.T) {
	checkLocatedTokens(t, "1.25 -2e+3 0.5E-2 7", []locatedToken{
		{token.FLOAT, "1.25", pos(0, 1, 1), pos(4, 1, 5)},
		{token.MINUS, "-", pos(5, 1, 6), pos(6, 1, 7)},
		{token.FLOAT, "2e+3", pos(6, 1, 7), pos(10, 1, 11)},
		{token.FLOAT, "0.5E-2", pos(11, 1, 12), pos(17, 1, 18)},
		{token.INT, "7", pos(18, 1, 19), pos(19, 1, 20)},
		{token.EOF, "", pos(19, 1, 20), pos(19, 1, 20)},
	})
}

func TestMalformedFloatTokens(t *testing.T) {
	for _, input := range []string{"1e", "1e+", "1.2E-"} {
		l := New(input)
		tok := l.NextToken()
		if tok.Type != token.ILLEGAL || tok.Literal != input {
			t.Fatalf("invalid exponent %q: %+v", input, tok)
		}
		if next := l.NextToken(); next.Type != token.EOF {
			t.Fatalf("expected EOF, got %+v", next)
		}
	}
}
