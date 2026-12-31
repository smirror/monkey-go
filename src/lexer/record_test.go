package lexer

import (
	"monkey-go/src/token"
	"testing"
)

func TestDotAndFloatLexing(t *testing.T) {
	l := New("a.x 1.5 1.foo")
	for _, want := range []token.TokenType{token.IDENT, token.DOT, token.IDENT, token.FLOAT, token.INT, token.DOT, token.IDENT, token.EOF} {
		if got := l.NextToken(); got.Type != want {
			t.Fatalf("got %s, want %s", got.Type, want)
		}
	}
}
