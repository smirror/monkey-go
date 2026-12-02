package lexer

import (
	"monkey-go/src/token"
	"testing"
)

func TestTypeSyntaxTokens(t *testing.T) {
	checkLocatedTokens(t, "i64|f32->x2>=1||true", []locatedToken{
		{token.IDENT, "i64", pos(0, 1, 1), pos(3, 1, 4)},
		{token.PIPE, "|", pos(3, 1, 4), pos(4, 1, 5)},
		{token.IDENT, "f32", pos(4, 1, 5), pos(7, 1, 8)},
		{token.ARROW, "->", pos(7, 1, 8), pos(9, 1, 10)},
		{token.IDENT, "x2", pos(9, 1, 10), pos(11, 1, 12)},
		{token.GTE, ">=", pos(11, 1, 12), pos(13, 1, 14)},
		{token.INT, "1", pos(13, 1, 14), pos(14, 1, 15)},
		{token.OR, "||", pos(14, 1, 15), pos(16, 1, 17)},
		{token.TRUE, "true", pos(16, 1, 17), pos(20, 1, 21)},
		{token.EOF, "", pos(20, 1, 21), pos(20, 1, 21)},
	})
}
