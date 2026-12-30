package lexer

import (
	"monkey-go/src/token"
	"testing"
)

func TestRadixAndSeparatorTokenBoundaries(t *testing.T) {
	l := New("0x1e3+0b1010_0101+0o77+077+1_000+1_2.5e-1+0xFF.member")
	want := []token.Token{
		{Type: token.INT, Literal: "0x1e3"}, {Type: token.PLUS, Literal: "+"},
		{Type: token.INT, Literal: "0b1010_0101"}, {Type: token.PLUS, Literal: "+"},
		{Type: token.INT, Literal: "0o77"}, {Type: token.PLUS, Literal: "+"},
		{Type: token.INT, Literal: "077"}, {Type: token.PLUS, Literal: "+"},
		{Type: token.INT, Literal: "1_000"}, {Type: token.PLUS, Literal: "+"},
		{Type: token.FLOAT, Literal: "1_2.5e-1"}, {Type: token.PLUS, Literal: "+"},
		{Type: token.INT, Literal: "0xFF"}, {Type: token.DOT, Literal: "."},
		{Type: token.IDENT, Literal: "member"}, {Type: token.EOF},
	}
	for _, expected := range want {
		got := l.NextToken()
		if got.Type != expected.Type || got.Literal != expected.Literal {
			t.Fatalf("got %+v, want %+v", got, expected)
		}
	}
}
