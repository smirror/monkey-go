package lexer

import (
	"monkey-go/src/token"
	"testing"
)

func TestMatchTokens(t *testing.T) {
	l := New("match x { Some(v) => v, None => 0 } = == >= ->")
	want := []token.TokenType{token.MATCH, token.IDENT, token.LBRACE, token.IDENT,
		token.LPAREN, token.IDENT, token.RPAREN, token.FAT_ARROW, token.IDENT,
		token.COMMA, token.IDENT, token.FAT_ARROW, token.INT, token.RBRACE,
		token.ASSIGN, token.EQ, token.GTE, token.ARROW, token.EOF}
	for _, kind := range want {
		if got := l.NextToken(); got.Type != kind {
			t.Fatalf("token %v, want %v", got, kind)
		}
	}
}
