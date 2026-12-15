package lexer

import (
	"monkey-go/src/token"
	"testing"
)

func TestNextTokenWithComments(t *testing.T) {
	l := NewWithFilename("a.mk", "  // x\r\n /* a /* c */ */42 /* !")
	for _, tc := range []struct {
		kind token.TokenType
		raw  string
		line int
	}{
		{token.COMMENT, "// x", 1},
		{token.COMMENT, "/* a /* c */ */", 2},
		{token.INT, "42", 2},
		{token.ILLEGAL, "/* !", 2},
		{token.EOF, "", 2},
	} {
		got := l.NextTokenWithComments()
		s := got.Span
		if got.Type != tc.kind || got.Literal != tc.raw {
			t.Fatalf("got %s %q, want %+v", got.Type, got.Literal, tc)
		}
		if s.Start.Line != tc.line || s.Source.Text[s.Start.Offset:s.End.Offset] != tc.raw {
			t.Fatalf("%+v, want %+v", got, tc)
		}
	}
}
