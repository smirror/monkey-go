package lexer

import "monkey-go/src/token"

// NextTokenWithComments keeps the same token boundaries as NextToken
// and also reports whole comments for tools that preserve source spelling.
func (l *Lexer) NextTokenWithComments() token.Token {
	l.skipWhitespace()
	if !l.atComment() {
		return l.NextToken()
	}
	start := l.current
	if invalid := l.skipComment(); invalid != nil {
		return *invalid
	}
	return token.Token{
		Type: token.COMMENT, Literal: l.input[start.Offset:l.position],
		Span: token.Span{Source: l.source, Start: start, End: l.current},
	}
}

// Block comments may nest. Neither strings nor line comments are interpreted
// inside a block comment: only matching pairs of comment delimiters matter.
func (l *Lexer) skipBlockComment() *token.Token {
	start := l.current
	l.readRune()
	l.readRune()
	depth := 1
	for !l.atEnd() {
		delta := l.blockCommentDelta()
		if delta != 0 {
			depth += delta
			l.readRune()
		}
		l.readRune()
		if depth == 0 {
			return nil
		}
	}
	return &token.Token{
		Type:         token.ILLEGAL,
		Literal:      l.input[start.Offset:l.position],
		Span:         token.Span{Source: l.source, Start: start, End: l.current},
		LexicalError: "unterminated block comment",
		Incomplete:   true,
	}
}

func (l *Lexer) blockCommentDelta() int {
	switch [2]rune{l.r, l.peekRune()} {
	case [2]rune{'/', '*'}:
		return 1
	case [2]rune{'*', '/'}:
		return -1
	default:
		return 0
	}
}
