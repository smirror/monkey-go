package lexer

import (
	"monkey-go/src/token"
)

// Saved outer fields stay immutable so parser checkpoints can copy a Lexer.
type interpolation struct {
	outer *interpolation
	depth int
}

func (l *Lexer) fieldBoundary() token.Token {
	switch l.r {
	case '(', '[', '{':
		l.field.depth++
	case ')', ']', '}':
		if l.field.depth > 0 {
			l.field.depth--
		} else if l.r == '}' {
			return l.interpolatedPart(false)
		}
	case ':':
		if l.field.depth == 0 {
			return l.formatSpec()
		}
	}
	return token.Token{}
}

func (l *Lexer) formatSpec() token.Token {
	l.readRune()
	start := l.position
	bad := token.Token{Type: token.ILLEGAL, LexicalError: "expected } after interpolation format"}
	tok := token.Token{Type: token.FORMAT_SPEC}
	for !l.atEnd() && l.r != '}' {
		switch l.r {
		case '"':
			if tok.Type == token.ILLEGAL && l.skipQuotedFormatText() {
				continue
			}
			l.readRune()
			l.field = *l.field.outer
			return bad
		case '{', '\n', '\r':
			tok = bad
		}
		l.readRune()
	}
	tok.Literal = l.input[start:l.position]
	return tok
}

// After a malformed specifier, a quoted "}" on that line is still text.
func (l *Lexer) skipQuotedFormatText() bool {
	after := *l
	if after.readString().Incomplete || after.current.Line != l.current.Line {
		return false
	}
	*l = after
	return true
}

// Each part consumes its opening quote or closing brace and the next delimiter.
func (l *Lexer) interpolatedPart(first bool) token.Token {
	l.readRune()
	start := l.position
	message := ""
	for !l.atEnd() {
		switch l.r {
		case '"':
			return l.finishPart(start, first, message)
		case '{', '}':
			if l.peekRune() == l.r {
				l.readRune()
				break
			}
			if l.r == '{' {
				return l.finishPart(start, first, message)
			}
			message = "unmatched } in interpolated string (use }})"
		case '\\':
			l.skipInterpolationEscape()
			continue
		}
		l.readRune()
	}
	return token.Token{Type: token.ILLEGAL, LexicalError: "unterminated interpolated string", Incomplete: true}
}

// Braces in a Unicode escape belong to the literal segment. Validate its
// digits in decodeString, just like an ordinary double-quoted string.
func (l *Lexer) skipInterpolationEscape() {
	l.readRune()
	if l.r != 'u' || l.peekRune() != '{' {
		l.readRune()
		return
	}
	l.skipScalarEscape()
}

func (l *Lexer) skipScalarEscape() {
	l.readRune() // opening brace
	l.readRune()
	for !l.atEnd() && l.r != '"' {
		end := l.r == '}'
		l.readRune()
		if end {
			return
		}
	}
}

// Keep scanning nested expressions even after an error in the preceding text.
func (l *Lexer) finishPart(start int, first bool, message string) token.Token {
	kind := l.partKind(l.r, first)
	value, escapeError := decodeString(l.input[start:l.position], true)
	l.readRune()
	if escapeError != "" {
		message = escapeError
	}
	if message != "" {
		return token.Token{Type: token.ILLEGAL, LexicalError: message}
	}
	return token.Token{Type: kind, Literal: value}
}

func (l *Lexer) partKind(delim rune, first bool) token.TokenType {
	if delim == '"' {
		if first {
			return token.STRING
		}
		l.field = *l.field.outer
		return token.INTERP_END
	}
	if !first {
		return token.INTERP_MIDDLE
	}
	outer := l.field
	l.field = interpolation{outer: &outer}
	return token.INTERP_START
}
